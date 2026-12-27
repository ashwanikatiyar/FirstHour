package session

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/constants"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/domain"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/event"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/id"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/logger"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/queue"
)

// activity is something in progress on a call that is expected to end.
type activity struct {
	active bool
	since  time.Time
}

func (a *activity) start() { a.active, a.since = true, time.Now() }
func (a *activity) stop()  { a.active = false }

// Dependencies are the parts a session works with.
type Dependencies struct {
	Log          *slog.Logger
	Events       event.Publisher
	Understander Understander
	Phrasebooks  Phrasebooks
	Timing       Timing
}

// Session is one live call.
type Session struct {
	Dependencies
	callID  domain.CallID
	person  domain.Caller
	search  domain.Search
	speaker Speaker
	mailbox *queue.Queue[message]

	// Everything below belongs to the goroutine in Run.
	unread     []message // taken from the mailbox but not handled yet
	caller     activity  // the caller is talking
	thinking   activity  // the caller finished, and the agent is working out a reply
	agent      activity  // the agent is talking, or is about to
	language   domain.Language
	turn       int           // counts what the caller said, to spot a late reply
	saying     spoken        // the agent's latest words
	voice      event.Speaker // who people watching a drill were last told about
	voiceHeard bool          // the agent's latest words have begun to play
	held       spoken        // a reply that waits to see if the caller says more
	current    *delivery     // the redirect being said now
	pending    *delivery     // the redirect waiting for its moment
	lastHeard  *domain.Redirect
	history    []Line                       // what was said, newest last
	leaveAt    time.Time                    // when the agent says goodbye
	quietSince time.Time                    // when somebody last spoke
	asked      bool                         // the agent has asked if anyone is there
	leaving    bool                         // the agent is saying goodbye
	parting    func(domain.Language) string // the goodbye, if there is a special one
	handedOver bool                         // the family takes over from here
}

// spoken is something for the agent to say. Translation is the same in English,
// for people who watch a drill.
type spoken struct{ text, translation string }

// delivery is one redirect on its way to being heard.
type delivery struct {
	redirect  domain.Redirect
	text      string // set when it is said, because the language may change before
	attempts  int
	startedAt time.Time
}

// New prepares a session. Nothing happens until Run.
func New(callID domain.CallID, person domain.Caller, search domain.Search, speaker Speaker, deps Dependencies) *Session {
	language := person.Language
	if language == "" {
		language = domain.English
	}
	return &Session{
		Dependencies: deps,
		callID:       callID,
		person:       person,
		search:       search,
		speaker:      speaker,
		language:     language,
		voice:        event.SpeakerNobody,
		mailbox:      queue.New[message](constants.SessionMailboxLimit),
	}
}

// SearchID identifies the search the call belongs to.
func (s *Session) SearchID() domain.SearchID { return s.search.ID }

// CallID identifies the call.
func (s *Session) CallID() domain.CallID { return s.callID }

// HandedOver reports whether the call must now be connected with the family. Ask
// only after Run.
func (s *Session) HandedOver() bool { return s.handedOver }

// Notify tells the session what happened on the line. It never waits, and it
// fails once the call is over.
func (s *Session) Notify(signal Signal) error { return s.mailbox.Put(signal) }

// End tells the caller that the search is over, and then ends the call.
func (s *Session) End() error { return s.mailbox.Put(searchOver{}) }

// Deliver asks the session to tell the caller about a redirect at the next
// moment that will not cut them off.
func (s *Session) Deliver(redirect domain.Redirect) error {
	return s.mailbox.Put(deliverRedirect{redirect})
}

// Run handles the call until the caller hangs up, ctx ends, or the line fails.
func (s *Session) Run(ctx context.Context) error {
	ctx = logger.With(ctx,
		slog.String(constants.LogKeySearchID, string(s.search.ID)),
		slog.String(constants.LogKeyCallID, string(s.callID)),
	)
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	defer s.finish(context.WithoutCancel(ctx))

	s.publish(ctx, event.CallStarted{CallID: s.callID, Caller: s.person})
	if s.person.Searching && s.person.Position != nil {
		s.publish(ctx, event.SearcherAvailable{Searcher: domain.Searcher{CallID: s.callID, Position: *s.person.Position}})
	}
	s.leaveAt = time.Now().Add(s.Timing.MaxLength)
	if err := s.say(ctx, s.phrase(s.opening), false); err != nil {
		return err
	}

	timer := time.NewTimer(s.untilDeadline())
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-timer.C:
			if err := s.onDeadline(ctx); err != nil {
				return err
			}
		case <-s.mailbox.Ready():
			s.unread = s.mailbox.TakeAll()
			for len(s.unread) > 0 {
				received := s.unread[0]
				s.unread = s.unread[1:]
				if _, over := received.(HungUp); over {
					return nil
				}
				s.quietSince = time.Now()
				if err := s.handle(ctx, received); err != nil {
					return err
				}
				if s.parting != nil { // perhaps the caller lets the agent speak now
					if err := s.checkTheTime(ctx); err != nil {
						return err
					}
				}
				s.showSpeaker(ctx)
				if s.handedOver {
					return nil
				}
			}
		}
		if s.leaving && (!s.agent.active || !time.Now().Before(s.leaveAt.Add(s.Timing.GoodbyeTime))) {
			return nil
		}
		timer.Reset(s.untilDeadline())
	}
}

func (s *Session) handle(ctx context.Context, received message) error {
	switch m := received.(type) {
	case CallerStartedSpeaking:
		s.caller.start()
		s.asked = false
	case CallerWentQuiet:
		s.caller.stop()
		return s.resume(ctx)
	case CallerInterrupted:
		s.onInterrupted(ctx, m.Heard)
	case CallerFinishedTurn:
		s.onCallerFinished(ctx, m)
	case AgentStartedSpeaking:
		s.onAgentStarted(ctx)
	case AgentFinishedSpeaking:
		return s.onAgentFinished(ctx)
	case understood:
		return s.onUnderstood(ctx, m)
	case searchOver:
		s.part(func(language domain.Language) string {
			return s.Phrasebooks(language).SearchOver(s.search.Subject.In(language))
		})
	case deliverRedirect:
		return s.onRedirect(ctx, m.redirect)
	}
	return nil
}

// onRedirect stores a redirect and says it if this is a good moment.
func (s *Session) onRedirect(ctx context.Context, redirect domain.Redirect) error {
	arriving := &delivery{redirect: redirect}
	if s.leaving {
		s.undelivered(ctx, arriving, event.UndeliveredCallEnded)
		return nil
	}
	if s.pending != nil {
		if s.pending.redirect.News.Outranks(redirect.News) {
			s.undelivered(ctx, arriving, event.UndeliveredReplaced)
			return nil
		}
		s.undelivered(ctx, s.pending, event.UndeliveredReplaced)
	}
	s.pending = arriving
	return s.speakPending(ctx)
}

// speakPending says the waiting redirect if nobody would be cut off.
//
// The caller is never interrupted. The agent interrupts itself only with
// news that changes where somebody is looking. Anything else waits for the current words to end.
func (s *Session) speakPending(ctx context.Context) error {
	if s.pending == nil || s.leaving {
		return nil
	}
	if !time.Now().Before(s.pending.redirect.ExpiresAt) {
		s.undelivered(ctx, s.pending, event.UndeliveredExpired)
		s.pending = nil
		return nil
	}

	alreadySayingCertain := s.current != nil && s.current.redirect.News.Certain()
	replace := s.agent.active && s.pending.redirect.News.Interrupts() && !alreadySayingCertain
	if s.caller.active || s.thinking.active || (s.agent.active && !replace) {
		return nil
	}

	if s.current != nil {
		s.undelivered(ctx, s.current, event.UndeliveredReplaced)
	}
	s.current, s.pending = s.pending, nil
	s.current.attempts++
	s.current.startedAt = time.Now()
	words := s.phrase(func(language domain.Language) string {
		if s.current.redirect.News == domain.NewsFamily && s.search.Family != nil {
			return s.Phrasebooks(language).Family(s.search.Subject.In(language), s.search.Family.Name)
		}
		return s.Phrasebooks(language).Redirect(s.search.Subject.In(language), s.current.redirect.News, s.search.PlaceIn(language, s.current.redirect.Place))
	})
	s.current.text = words.text
	return s.say(ctx, words, replace)
}

func (s *Session) onCallerFinished(ctx context.Context, said CallerFinishedTurn) {
	s.caller.stop()
	s.asked = false
	if s.leaving {
		return
	}
	s.followLanguage(said)
	s.thinking.start()
	s.held = spoken{} // the caller has moved on
	s.turn++
	turn := Turn{
		Search: s.search, CallID: s.callID, Text: said.Text, Language: s.language, History: slices.Clone(s.history),
		Redirect: s.lastHeard, HeardAt: time.Now(),
	}
	s.remember(Line{Text: said.Text})
	s.show(ctx, event.LineSpoken{CallID: s.callID, Text: said.Text, Language: s.language, Translation: said.Translation})
	number := s.turn
	go func() { // slow work happens elsewhere, so the mailbox keeps moving
		ctx, cancel := context.WithTimeout(ctx, s.Timing.UnderstandTimeout)
		defer cancel()
		result, err := s.Understander.Understand(ctx, turn)
		_ = s.mailbox.Put(understood{turn: number, result: result, err: err}) // fails only if the call is over
	}()
}

func (s *Session) onUnderstood(ctx context.Context, m understood) error {
	reply := spoken{text: m.result.Reply, translation: m.result.Translation}
	if m.err != nil {
		s.Log.WarnContext(ctx, "could not understand the caller", slog.Any(constants.LogKeyError, m.err))
		reply = s.phrase(func(language domain.Language) string { return s.Phrasebooks(language).DidNotCatch() })
	}
	if offer := m.result.Offer; offer != nil {
		s.publish(ctx, event.SearcherAvailable{Searcher: domain.Searcher{CallID: s.callID, Position: offer.Point}})
	}
	if facts := m.result.Sighting; facts != nil {
		s.publish(ctx, event.SightingReported{Sighting: s.sighting(*facts)})
	}

	if m.result.NobodyThere && s.lastHeard != nil {
		s.publish(ctx, event.PlaceEmpty{CallID: s.callID, Redirect: *s.lastHeard})
		s.lastHeard = nil // they are not on their way there any more
	}

	if m.result.StopCalling && s.person.Neighbor != "" {
		s.publish(ctx, event.NeighborLeft{Neighbor: s.person.Neighbor})
		s.thinking.stop()
		s.part(func(language domain.Language) string { return s.Phrasebooks(language).Removed() })
		return nil
	}
	if m.turn != s.turn {
		return nil // the caller has said something newer; what they reported still counts
	}
	s.thinking.stop()
	s.held = reply
	return s.resume(ctx)
}

// resume says whatever was waiting for the caller: first the reply to what they
// said, then any redirect.
func (s *Session) resume(ctx context.Context) error {
	if s.leaving {
		return nil
	}
	if s.held.text == "" || s.caller.active || s.thinking.active {
		return s.speakPending(ctx)
	}
	reply := s.held
	s.held = spoken{}
	return s.say(ctx, reply, false)
}

func (s *Session) onInterrupted(ctx context.Context, heard string) {
	s.agent.stop()
	s.caller.start()
	if s.current == nil {
		return
	}
	interrupted := s.current
	s.current = nil

	switch {
	case heardEnough(heard, interrupted.text, s.Timing.HeardRatio):
		s.delivered(ctx, interrupted)
	case s.pending != nil:
		s.undelivered(ctx, interrupted, event.UndeliveredReplaced)
	case interrupted.attempts < s.Timing.RedirectAttempts:
		s.pending = interrupted // try again when the caller has finished
	default:
		s.undelivered(ctx, interrupted, event.UndeliveredInterrupted)
	}
}

func (s *Session) onAgentStarted(ctx context.Context) {
	if !s.agent.active || s.voiceHeard {
		return
	}
	s.voiceHeard = true
	s.show(ctx, event.LineSpoken{
		CallID: s.callID, ByAgent: true, Text: s.saying.text, Language: s.language, Translation: s.saying.translation,
	})
	if s.current != nil {
		s.current.startedAt = time.Now()
	}
}

func (s *Session) onAgentFinished(ctx context.Context) error {
	if !s.agent.active || !s.voiceHeard {
		return nil // the end of earlier words that were replaced
	}
	if s.current != nil {
		s.delivered(ctx, s.current)
		s.current = nil
	}
	s.agent.stop()
	return s.speakPending(ctx)
}

// onDeadline runs when a redirect may have expired or a signal never came.
func (s *Session) onDeadline(ctx context.Context) error {
	for _, waiting := range s.activities() {
		if !waiting.active || time.Since(waiting.since) < s.Timing.StuckAfter {
			continue
		}
		s.Log.WarnContext(ctx, "the line went quiet without a signal; continuing")
		waiting.stop()
		if waiting == &s.agent && s.current != nil { // nobody knows whether it was heard
			s.undelivered(ctx, s.current, event.UndeliveredFailed)
			s.current = nil
		}
	}
	if err := s.resume(ctx); err != nil {
		return err
	}
	return s.checkTheTime(ctx)
}

// checkTheTime ends a call that has lasted long enough or that nobody is on.
func (s *Session) checkTheTime(ctx context.Context) error {
	now := time.Now()
	switch {
	case s.leaving:
		return nil
	case !now.Before(s.leaveAt):
		if s.caller.active && now.Before(s.leaveAt.Add(s.Timing.GoodbyeTime)) {
			return nil // let them finish, but not for long
		}
		return s.leave(ctx)
	case s.anyoneActive():
		return nil
	case s.asked && now.Sub(s.quietSince) >= s.Timing.LeaveAfter:
		return s.leave(ctx)
	case !s.asked && now.Sub(s.quietSince) >= s.Timing.AskAfter:
		s.asked = true
		return s.say(ctx, s.phrase(func(language domain.Language) string { return s.Phrasebooks(language).StillThere() }), false)
	}
	return nil
}

// part makes Run say goodbye for a reason, as soon as the caller lets it.
func (s *Session) part(words func(domain.Language) string) {
	if !s.leaving {
		s.parting, s.leaveAt = words, time.Now()
	}
}

// leave says goodbye. The call ends once those words are over.
func (s *Session) leave(ctx context.Context) error {
	s.leaving = true
	s.leaveAt = time.Now() // starts the time a goodbye may take
	words := s.parting
	if words == nil {
		words = func(language domain.Language) string { return s.Phrasebooks(language).Goodbye() }
	}
	return s.say(ctx, s.phrase(words), s.agent.active)
}

func (s *Session) anyoneActive() bool {
	return s.caller.active || s.thinking.active || s.agent.active
}

func (s *Session) activities() []*activity {
	return []*activity{&s.caller, &s.thinking, &s.agent}
}

func (s *Session) untilDeadline() time.Duration {
	wait := s.Timing.StuckAfter
	for _, waiting := range s.activities() {
		if waiting.active {
			wait = min(wait, s.Timing.StuckAfter-time.Since(waiting.since))
		}
	}
	if s.pending != nil {
		wait = min(wait, time.Until(s.pending.redirect.ExpiresAt))
	}
	return max(min(wait, s.untilCheck()), 0)
}

// untilCheck is how long checkTheTime has nothing to do.
func (s *Session) untilCheck() time.Duration {
	wait := time.Until(s.leaveAt)
	switch {
	case s.leaving:
		return time.Until(s.leaveAt.Add(s.Timing.GoodbyeTime))
	case wait <= 0:
		return time.Until(s.leaveAt.Add(s.Timing.GoodbyeTime))
	case s.anyoneActive():
		return wait
	case s.asked:
		return min(wait, s.Timing.LeaveAfter-time.Since(s.quietSince))
	}
	return min(wait, s.Timing.AskAfter-time.Since(s.quietSince))
}

// followLanguage switches to the language the caller speaks. A word or two is not
// enough, because names and "no" sound alike in many languages.
func (s *Session) followLanguage(said CallerFinishedTurn) {
	heard, known := domain.ParseLanguage(said.Language)
	if known && len(strings.Fields(said.Text)) >= constants.LanguageSwitchWords {
		s.language = heard
	}
}

func (s *Session) opening(language domain.Language) string {
	return s.Phrasebooks(language).Opening(s.search.Subject.In(language), s.search.IsDrill)
}

// phrase words something in the caller's language, and in English for people who
// watch.
func (s *Session) phrase(in func(domain.Language) string) spoken {
	words := spoken{text: in(s.language)}
	if s.language != domain.English {
		words.translation = in(domain.English)
	}
	return words
}

func (s *Session) say(ctx context.Context, words spoken, replace bool) error {
	s.agent.start()
	s.voiceHeard = false
	s.saying = words
	s.remember(Line{ByAgent: true, Text: words.text})
	if err := s.speaker.Say(ctx, Utterance{Text: words.text, Language: s.language, ReplaceCurrent: replace}); err != nil {
		return fmt.Errorf("speak on call: %w", err)
	}
	return nil
}

func (s *Session) remember(line Line) {
	s.history = append(s.history, line)
	if extra := len(s.history) - constants.SessionHistoryLimit; extra > 0 {
		s.history = slices.Delete(s.history, 0, extra)
	}
}

func (s *Session) sighting(facts Facts) domain.Sighting {
	return domain.Sighting{
		ID:         domain.SightingID(id.New(constants.IDPrefixSighting)),
		SearchID:   s.search.ID,
		CallID:     s.callID,
		Place:      facts.Place,
		Point:      facts.Point,
		SeenAt:     facts.SeenAt,
		Direction:  facts.Direction,
		Appearance: facts.Appearance,
		Certainty:  facts.Certainty,
		ReportedAt: time.Now(),
		Witness:    s.person.Witness,
	}
}

func (s *Session) delivered(ctx context.Context, d *delivery) {
	if d.redirect.News.Sends() {
		s.lastHeard = &d.redirect
	}
	s.handedOver = d.redirect.News == domain.NewsFamily
	s.publish(ctx, event.RedirectSpoken{Redirect: d.redirect, StartedAt: d.startedAt, FinishedAt: time.Now()})
}

func (s *Session) undelivered(ctx context.Context, d *delivery, reason event.UndeliveredReason) {
	s.publish(ctx, event.RedirectUndelivered{Redirect: d.redirect, Reason: reason})
}

func (s *Session) publish(ctx context.Context, payload event.Payload) {
	if err := s.Events.Publish(ctx, s.search.ID, payload); err != nil && !errors.Is(err, event.ErrBusClosed) {
		s.Log.ErrorContext(ctx, "could not publish event",
			slog.String(constants.LogKeyEvent, string(payload.EventType())), slog.Any(constants.LogKeyError, err))
	}
}

// showSpeaker tells people watching a drill when a different voice is heard.
func (s *Session) showSpeaker(ctx context.Context) {
	speaker := event.SpeakerNobody
	switch {
	case s.caller.active:
		speaker = event.SpeakerCaller
	case s.agent.active && s.voiceHeard:
		speaker = event.SpeakerAgent
	}
	if speaker != s.voice {
		s.voice = speaker
		s.show(ctx, event.VoiceChanged{CallID: s.callID, Speaker: speaker})
	}
}

// show publishes something meant only for people watching a drill.
func (s *Session) show(ctx context.Context, payload event.Payload) {
	if s.search.IsDrill {
		s.publish(ctx, payload)
	}
}

// finish reports everything the caller did not hear, so someone else can go.
func (s *Session) finish(ctx context.Context) {
	for _, d := range []*delivery{s.current, s.pending} {
		if d != nil {
			s.undelivered(ctx, d, event.UndeliveredCallEnded)
		}
	}
	for _, late := range append(s.unread, s.mailbox.Close()...) {
		if m, ok := late.(deliverRedirect); ok {
			s.undelivered(ctx, &delivery{redirect: m.redirect}, event.UndeliveredCallEnded)
		}
	}
	s.publish(ctx, event.CallEnded{CallID: s.callID, Caller: s.person})
}

func heardEnough(heard, text string, ratio float64) bool {
	total := utf8.RuneCountInString(text)
	return total > 0 && float64(utf8.RuneCountInString(heard)) >= ratio*float64(total)
}
