// Package app builds every object, connects them, and runs the service.
package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"time"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/config"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/constants"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/domain"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/drill"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/dto/response"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/engine"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/handler"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/integration/telephony/twilio"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/middleware"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/prompt"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/repository/memory"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/repository/postgres"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/route"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/service"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/ratelimit"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/signer"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/simulation"
)

// App is the assembled service.
type App struct {
	cfg      config.Config
	log      *slog.Logger
	engine   *engine.Engine
	stage    *simulation.Stage
	drills   *service.DrillService
	story    *service.Timeline
	searches *service.SearchService // nil without a community
	voice    *Voice                 // nil when no phone account is set up
	db       *postgres.DB           // nil when nothing is kept
	router   http.Handler
}

// Option changes how the service is assembled.
type Option func(*options)

type options struct {
	twilioAPI   string
	recallAfter time.Duration
}

// WithTwilioAPI replaces the address of Twilio's API, for tests.
func WithTwilioAPI(address string) Option { return func(o *options) { o.twilioAPI = address } }

// WithRecallAfter replaces how long to wait before neighbors are called back after
// a restart, for tests.
func WithRecallAfter(wait time.Duration) Option { return func(o *options) { o.recallAfter = wait } }

// New connects every part of the service.
func New(cfg config.Config, log *slog.Logger, changes ...Option) (*App, error) {
	chosen := options{twilioAPI: constants.TwilioAPIURL, recallAfter: constants.SearchRecallAfter}
	for _, change := range changes {
		change(&chosen)
	}
	store := memory.NewStore()
	app := &App{cfg: cfg, log: log, engine: engine.New(cfg, log, store)}
	var usage service.UsageStore = store
	var checkers []handler.Checker
	if cfg.Database.Address.IsSet() {
		db, err := postgres.Open(cfg.Database.Address.Reveal())
		if err != nil {
			return nil, err
		}
		app.db, usage, checkers = db, db, append(checkers, db)
		app.engine.Keep(db)
	}
	timeline := service.NewTimeline()
	app.story = timeline
	app.engine.React(constants.EventConsumerTimeline, timeline.Handle)
	app.stage = simulation.NewStage(log, app.engine)
	app.drills = service.NewDrillService(log, store, app.engine.Events(), practice(cfg.Twilio.Family), service.DrillLimits{
		OpenFor: constants.DrillOpenFor, KeepFor: constants.DrillKeepFor, Most: constants.DrillMost,
	})

	community, err := app.openCommunity(store)
	if err != nil {
		return nil, err
	}
	tokens := signer.New() // drills live in memory, so their tokens may end with the process too
	if community != nil {
		if tokens, err = signer.From(cfg.Community.PhoneKey.Reveal()); err != nil {
			return nil, err
		}
	}
	visitors := middleware.Visitors{Header: cfg.HTTP.ClientIPHeader, Proxies: cfg.HTTP.Proxies}
	handlers := route.Handlers{
		Health:        handler.NewHealth(log, checkers...),
		Drill:         handler.NewDrill(log, app.drills, tokens, nil, ""),
		Community:     handler.NewCommunity(log, nil, response.Consent{}, ""),
		Search:        handler.NewSearch(log, nil, tokens),
		Watch:         handler.NewWatch(log, timeline, tokens, []string{cfg.HTTP.WebsiteURL}),
		AllowWebsite:  middleware.AllowOrigin(cfg.HTTP.WebsiteURL),
		LimitDrills:   middleware.Limit(ratelimit.New(constants.DrillsPerVisitor, constants.VisitorPeriod), visitors),
		LimitSearches: middleware.Limit(ratelimit.New(constants.SearchesPerVisitor, constants.VisitorPeriod), visitors),
		LimitReads:    middleware.Limit(ratelimit.New(constants.ReadsPerVisitor, constants.VisitorPeriod), visitors),
	}
	if cfg.Twilio.Enabled() {
		app.voice = NewVoice(cfg, log, app.engine, store, usage, app.drills, tokens, community, chosen.twilioAPI)
		if community != nil {
			about := community.enrollment.Community()
			consent := response.Consent{Version: prompt.ConsentVersion, Text: prompt.Consent(about.Name)}
			var archive service.SearchArchive // stays nil without a database
			if app.db != nil {
				archive = app.db
			}
			app.searches = service.NewSearchService(log, about, store, community.neighbors, app.voice.calls, app.engine.Events(), archive, chosen.recallAfter)
			handlers.Community = handler.NewCommunity(log, community.enrollment, consent, cfg.Twilio.From.E164())
			handlers.Search = handler.NewSearch(log, app.searches, tokens)
		}
		handlers.Drill = handler.NewDrill(log, app.drills, tokens, app.voice.budget, cfg.Twilio.From.E164())
		handlers.Twilio = app.voice.Handler()
		handlers.TwilioOnly = middleware.TwilioOnly(log, cfg.HTTP.PublicURL, twilio.NewVerifier(cfg.Twilio.AuthToken.Reveal()))
	}
	app.router = route.New(log, handlers)
	return app, nil
}

// practice describes each new drill. Family is the phone of whoever plays the
// relative, if anyone does.
func practice(family domain.PhoneNumber) func(time.Time) domain.Search {
	return func(now time.Time) domain.Search {
		search := drill.Walter(now)
		search.Family.Phone = family
		return search
	}
}

// Run serves requests until ctx ends, then lets requests in progress finish.
func (a *App) Run(ctx context.Context) error {
	var listen net.ListenConfig
	listener, err := listen.Listen(ctx, "tcp", net.JoinHostPort("", strconv.Itoa(a.cfg.HTTP.Port)))
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	return a.serve(ctx, listener)
}

func (a *App) serve(ctx context.Context, listener net.Listener) error {
	// Calls end after the web server stops, so events outlive ctx until then.
	if a.db != nil {
		defer func() { _ = a.db.Close() }()
	} else {
		a.log.WarnContext(ctx, "no database is set, so call minutes and searches are forgotten on restart")
	}
	a.engine.Start(context.WithoutCancel(ctx))
	defer a.engine.Stop()
	defer a.stage.Close()
	defer a.story.Close()
	cleanCtx, stopCleaning := context.WithCancel(context.WithoutCancel(ctx))
	defer stopCleaning()
	go a.drills.Clean(cleanCtx)
	if a.searches != nil {
		if err := a.searches.Restore(cleanCtx); err != nil { // Clean tries again
			a.log.ErrorContext(ctx, "could not go on with open searches yet", slog.Any(constants.LogKeyError, err))
		}
		go a.searches.Clean(cleanCtx)
	}
	if a.voice != nil {
		defer a.voice.Close()
	}

	// No write timeout: live map and relay sockets stay open for minutes.
	server := &http.Server{
		Handler:           a.router,
		ReadHeaderTimeout: constants.HTTPReadHeaderTimeout,
		ReadTimeout:       constants.HTTPReadTimeout,
		IdleTimeout:       constants.HTTPIdleTimeout,
		MaxHeaderBytes:    constants.HTTPMaxHeaderBytes,
		ErrorLog:          slog.NewLogLogger(a.log.Handler(), slog.LevelWarn),
	}

	failed := make(chan error, 1)
	go func() { failed <- server.Serve(listener) }()
	a.log.InfoContext(ctx, "server started", slog.String("address", listener.Addr().String()))

	select {
	case err := <-failed:
		return fmt.Errorf("serve: %w", err)
	case <-ctx.Done():
	}

	a.log.InfoContext(ctx, "server stopping")
	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), a.cfg.App.ShutdownTimeout)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		return errors.Join(fmt.Errorf("shutdown: %w", err), server.Close())
	}
	return nil
}
