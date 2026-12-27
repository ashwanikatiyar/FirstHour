package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"sync"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/config"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/constants"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/domain"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/dto/twiml"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/engine"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/handler"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/integration/ai/openai"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/integration/telephony/twilio"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/prompt"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/service"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/session"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/socket"
)

var (
	errStopping = errors.New("the server is stopping")
	errNotLive  = errors.New("a call came back after it had ended")
)

// Voice runs real phone calls on the engine.
type Voice struct {
	log          *slog.Logger
	settings     handler.TwilioSettings
	engine       *engine.Engine
	calls        *service.CallService
	budget       *service.BudgetService
	signUps      handler.SignUps // nil without a community
	understander session.Understander

	mu      sync.Mutex
	stopped bool
	stop    chan struct{}
	live    sync.WaitGroup
	lines   map[domain.CallID]*twilio.Resumable // calls that Twilio may connect again
}

// NewVoice connects the phone account to the engine. APIURL is where Twilio's
// API lives, which tests replace.
func NewVoice(cfg config.Config, log *slog.Logger, running *engine.Engine, store service.CallStore, usage service.UsageStore, drills *service.DrillService, alias service.Aliaser, community *neighborhood, apiURL string) *Voice {
	webhook := func(path string) string { return publicAddress(cfg.HTTP.PublicURL, cfg.HTTP.PublicURL.Scheme, path) }
	v := &Voice{
		log: log, engine: running, stop: make(chan struct{}), lines: make(map[domain.CallID]*twilio.Resumable), understander: NewUnderstander(cfg.AI),
		settings: handler.TwilioSettings{
			AccountSID: cfg.Twilio.AccountSID,
			Agent: twiml.Agent{
				RelayURL: publicAddress(cfg.HTTP.PublicURL, constants.SchemeSecureSocket, constants.PathRelay),
				EndedURL: webhook(constants.PathVoiceEnded),
				Listen:   cfg.Call.Language,
			},
			CodeURL:         webhook(constants.PathVoiceCode),
			FamilyJoinedURL: webhook(constants.PathFamilyJoined),
			Family: twiml.Relative{
				CallerID:    cfg.Twilio.From.E164(),
				GreetingURL: webhook(constants.PathVoiceFamily),
				EndedURL:    webhook(constants.PathFamilyEnded),
			},
			Words: handler.Announcements{
				AskCode: prompt.AskCode, WrongCode: prompt.WrongCode, Closed: prompt.Closed, Broken: prompt.Broken,
				SignUp: map[service.SignUpOutcome]string{
					service.SignUpDone: prompt.SignedUp, service.SignUpLeft: prompt.SignedOut, service.SignUpHiddenNumber: prompt.NumberHidden,
				},
				FamilyMissed: prompt.FamilyMissed, FamilyGreeting: prompt.FamilyGreeting,
			},
		},
	}
	client := twilio.NewClient(twilio.Settings{
		BaseURL:    apiURL,
		AccountSID: cfg.Twilio.AccountSID,
		AuthToken:  cfg.Twilio.AuthToken.Reveal(),
		From:       cfg.Twilio.From,
		Agent:      v.settings.Agent,
		StatusURL:  webhook(constants.PathVoiceStatus),
		MaxLength:  cfg.Call.MaxLength,
	})
	limits := domain.UsageLimits{Daily: cfg.Call.DailyMinutes, Total: cfg.Call.TotalMinutes}
	v.budget = service.NewBudgetService(usage, cfg.Call.Enabled, limits, cfg.Call.MaxLength)
	var directory service.Directory // stays nil without a community
	if community != nil {
		directory, v.signUps = community.enrollment, community.enrollment
	}
	v.calls = service.NewCallService(log, store, drills, client, v.budget, alias, running.Events(), directory, cfg.Twilio.Neighbors)
	running.ConnectFamily(v.calls)
	return v
}

// NewUnderstander connects the AI model that was chosen in the settings.
func NewUnderstander(cfg config.AI) session.Understander {
	return openai.NewUnderstander(openai.Settings{
		BaseURL: cfg.BaseURL, APIKey: cfg.APIKey.Reveal(), Model: cfg.Model, ReasoningEffort: cfg.ReasoningEffort,
	})
}

// Handler answers Twilio's requests.
func (v *Voice) Handler() *handler.Twilio {
	return handler.NewTwilio(v.log, v.calls, v, v.signUps, v.settings)
}

// RunLine holds the conversation on one relay socket, until either side ends it.
func (v *Voice) RunLine(ctx context.Context, connection socket.Socket) error {
	if !v.enter() {
		return errStopping
	}
	defer v.live.Done()
	// Stopping the server ends the conversation but not yet the line, because
	// closing the line first would drop the caller with an error.
	lineCtx, closeLine := context.WithCancel(ctx)
	defer closeLine()
	ctx, endCall := context.WithCancel(ctx)
	defer endCall()
	go func() {
		select {
		case <-v.stop:
			endCall()
		case <-ctx.Done():
		}
	}()

	opening, err := twilio.Introduce(ctx, connection)
	if err != nil {
		return err
	}
	if opening.AccountSID != v.settings.AccountSID {
		return fmt.Errorf("%w: another account", twilio.ErrNoSetup)
	}
	call, search, err := v.calls.Connect(ctx, opening.CallID, opening.ProviderID)
	if err != nil {
		_ = twilio.GiveUp(lineCtx, connection) // the caller hears an apology instead of silence
		return err
	}
	if opening.Again {
		running := v.line(call.ID)
		if running == nil {
			_ = twilio.GiveUp(lineCtx, connection)
			return errNotLive
		}
		v.log.InfoContext(ctx, "a call is connected again")
		running.Resume(ctx, connection)
		return nil
	}
	resumable := twilio.NewResumable(connection)
	defer v.keep(call.ID, resumable)()
	connection = resumable

	handedOver := false
	defer func() {
		if handedOver { // the call goes on without the agent
			return
		}
		if err := v.calls.Left(context.WithoutCancel(ctx), call); err != nil {
			v.log.ErrorContext(ctx, "could not record the minutes of a call", slog.Any(constants.LogKeyError, err))
		}
	}()

	line := twilio.NewLine(v.log, connection)
	line.ExpectResume(resumable.Resumed())
	caller := domain.Caller{Witness: call.Witness, Neighbor: call.Neighbor, Language: call.Language, Position: call.Position}
	live := v.engine.NewSession(call.ID, caller, search, line, v.understander)
	line.Connect(live)
	lineEnded := make(chan error, 1)
	go func() { lineEnded <- line.Run(lineCtx) }()

	callErr := v.engine.RunCall(ctx, live)
	handedOver = live.HandedOver()
	// Both fail harmlessly if the caller has already hung up.
	_ = twilio.Leave(lineCtx, connection, handedOver)
	_ = connection.Close()
	closeLine()
	if err := errors.Join(callErr, <-lineEnded); err != nil && !errors.Is(err, context.Canceled) {
		return err
	}
	return nil
}

// line returns the call if it is live on this server.
func (v *Voice) line(id domain.CallID) *twilio.Resumable {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.lines[id]
}

// keep makes a call findable for a new connection until forget is called.
func (v *Voice) keep(id domain.CallID, line *twilio.Resumable) (forget func()) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.lines[id] = line
	return func() {
		v.mu.Lock()
		defer v.mu.Unlock()
		if v.lines[id] == line {
			delete(v.lines, id)
		}
	}
}

func (v *Voice) enter() bool {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.stopped {
		return false
	}
	v.live.Add(1)
	return true
}

// Close ends every live call and waits until they are over.
func (v *Voice) Close() {
	v.mu.Lock()
	if !v.stopped {
		v.stopped = true
		close(v.stop)
	}
	v.mu.Unlock()
	v.live.Wait()
	v.calls.Close()
}

func publicAddress(public *url.URL, scheme, path string) string {
	address := *public
	address.Scheme, address.Path = scheme, path
	return address.String()
}
