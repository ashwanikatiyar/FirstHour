package simulation

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/config"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/constants"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/domain"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/drill"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/engine"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/event"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/repository/memory"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/id"
)

// Moment is one thing that happened, for a reader to follow.
type Moment struct {
	At   time.Duration
	Who  string
	What string
	// Spoken is true for words said on a call, and false for a decision.
	Spoken bool
	Event  event.Payload
}

// Run plays a whole practice search on its own and passes each moment to watch,
// one at a time.
func Run(ctx context.Context, cfg config.Config, log *slog.Logger, script Script, watch func(Moment)) error {
	store := memory.NewStore()
	running := engine.New(cfg, log, store)
	started := time.Now()
	search := drill.Walter(started)
	search.ID = domain.SearchID(id.New(constants.IDPrefixSearch))
	if err := store.SaveSearch(ctx, search); err != nil {
		return fmt.Errorf("save search: %w", err)
	}

	running.Start(context.WithoutCancel(ctx))
	play := newPerformance(log, running, search, script)
	story := &narrator{names: make(map[domain.CallID]string, len(play.cast)), started: started, watch: watch}
	for callID, person := range play.cast {
		story.names[callID] = person.Name
	}
	var telling sync.WaitGroup
	events := running.Events().Subscribe("narrator")
	telling.Go(func() { story.tell(events) })
	play.run(ctx)
	running.Stop()
	telling.Wait()
	return ctx.Err()
}

// narrator turns events into sentences.
type narrator struct {
	names   map[domain.CallID]string
	started time.Time
	watch   func(Moment)
}

func (n *narrator) tell(events event.Subscription) {
	for e := range events.Events() {
		moment := n.moment(e.Payload)
		if moment.What == "" {
			continue
		}
		moment.At, moment.Event = e.OccurredAt.Sub(n.started), e.Payload
		n.watch(moment)
	}
}

func (n *narrator) moment(payload event.Payload) Moment {
	switch p := payload.(type) {
	case event.LineSpoken:
		who := n.names[p.CallID]
		if p.ByAgent {
			who = "agent to " + who
		}
		return Moment{Who: who, What: p.Text, Spoken: true}
	case event.SightingScored:
		return Moment{What: fmt.Sprintf("sighting at %s from %s: %s, score %d",
			p.Sighting.Place, n.names[p.Sighting.CallID], p.Assessment.Verdict, p.Assessment.Score)}
	case event.SightingNotFound:
		return Moment{What: fmt.Sprintf("%s found nobody at %s", n.names[p.By], p.Sighting.Place)}
	case event.RedirectOrdered:
		switch p.Redirect.News {
		case domain.NewsThanks:
			return Moment{What: "thank " + n.names[p.Redirect.CallID]}
		case domain.NewsCoach:
			return Moment{What: fmt.Sprintf("tell %s how to stay with the person", n.names[p.Redirect.CallID])}
		case domain.NewsFamily:
			return Moment{What: fmt.Sprintf("connect %s with the family", n.names[p.Redirect.CallID])}
		case domain.NewsLook, domain.NewsCheck, domain.NewsConfirmed:
		}
		return Moment{What: fmt.Sprintf("send %s to %s", n.names[p.Redirect.CallID], p.Redirect.Place)}
	case event.RedirectSpoken:
		return Moment{What: n.names[p.Redirect.CallID] + " heard the redirect"}
	case event.FamilyJoined:
		return Moment{What: fmt.Sprintf("%s is talking to %s, and the agent has left", p.Name, n.names[p.CallID])}
	case event.RedirectUndelivered:
		return Moment{What: fmt.Sprintf("%s did not hear the redirect: %s", n.names[p.Redirect.CallID], p.Reason)}
	}
	return Moment{}
}
