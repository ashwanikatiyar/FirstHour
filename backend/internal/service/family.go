package service

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/constants"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/domain"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/event"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/apperror"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/id"
)

// FamilyStore is what the family service needs to remember.
type FamilyStore interface {
	Search(ctx context.Context, id domain.SearchID) (domain.Search, error)
	// ClaimFamily returns false if somebody else is already being connected to
	// the family. ReleaseFamily lets another finder try.
	ClaimFamily(ctx context.Context, id domain.SearchID) (bool, error)
	ReleaseFamily(ctx context.Context, id domain.SearchID) error
}

// FamilyLine can connect a finder's call to the family.
type FamilyLine interface {
	// PrepareFamily makes sure the connection will work before the finder is told
	// about it. It returns false if it cannot.
	PrepareFamily(ctx context.Context, finder domain.CallID, search domain.Search) (bool, error)
	// CancelFamily undoes that.
	CancelFamily(ctx context.Context, finder domain.CallID) error
}

// FamilyService brings the family together with whoever found the person.
type FamilyService struct {
	log      *slog.Logger
	store    FamilyStore
	line     FamilyLine // nil if there are only simulated calls
	events   event.Publisher
	lifetime time.Duration
}

// NewFamilyService builds the service. Lifetime is how long the offer may wait
// to be said.
func NewFamilyService(log *slog.Logger, store FamilyStore, line FamilyLine, events event.Publisher, lifetime time.Duration) *FamilyService {
	return &FamilyService{log: log, store: store, line: line, events: events, lifetime: lifetime}
}

// Handle offers the family's call once the finder knows how to stay with the
// person, which matters more.
func (s *FamilyService) Handle(ctx context.Context, e event.Event) error {
	switch payload := e.Payload.(type) {
	case event.RedirectSpoken:
		if payload.Redirect.News == domain.NewsCoach {
			return s.offer(ctx, payload.Redirect)
		}
	case event.RedirectUndelivered:
		if payload.Redirect.News == domain.NewsFamily {
			return s.withdraw(ctx, payload.Redirect)
		}
	}
	return nil
}

func (s *FamilyService) offer(ctx context.Context, coached domain.Redirect) error {
	search, err := s.store.Search(ctx, coached.SearchID)
	if err != nil {
		return fmt.Errorf("load search: %w", err)
	}
	if search.Family == nil {
		return nil
	}
	first, err := s.store.ClaimFamily(ctx, search.ID)
	if err != nil {
		return fmt.Errorf("claim the family's call: %w", err)
	}
	if !first {
		return nil
	}
	if s.line != nil {
		ready, err := s.line.PrepareFamily(ctx, coached.CallID, search)
		if err != nil {
			s.log.WarnContext(ctx, "the family cannot be connected", slog.Any(constants.LogKeyError, err))
		}
		if !ready {
			return s.store.ReleaseFamily(ctx, search.ID)
		}
	}
	now := time.Now()
	return s.events.Publish(ctx, search.ID, event.RedirectOrdered{Redirect: domain.Redirect{
		ID:         domain.RedirectID(id.New(constants.IDPrefixRedirect)),
		SearchID:   search.ID,
		SightingID: coached.SightingID,
		CallID:     coached.CallID,
		Place:      coached.Place,
		Point:      coached.Point,
		News:       domain.NewsFamily,
		OrderedAt:  now,
		ExpiresAt:  now.Add(s.lifetime),
	}})
}

func (s *FamilyService) withdraw(ctx context.Context, missed domain.Redirect) error {
	if s.line != nil {
		if err := s.line.CancelFamily(ctx, missed.CallID); err != nil {
			return fmt.Errorf("cancel the family's call: %w", err)
		}
	}
	return s.store.ReleaseFamily(ctx, missed.SearchID)
}

var _ FamilyLine = (*CallService)(nil)

// PrepareFamily sets minutes aside for the family's side of a call. A finder it
// does not know is simulated, and so is their family.
func (s *CallService) PrepareFamily(ctx context.Context, finder domain.CallID, search domain.Search) (bool, error) {
	call, err := s.store.Call(ctx, finder)
	if apperror.CodeOf(err) == apperror.CodeNotFound {
		return true, nil
	}
	if err != nil {
		return false, fmt.Errorf("load call: %w", err)
	}
	if !search.Family.Phone.IsSet() || s.budget.Left(call) < constants.FamilyShortestTalk {
		return false, nil
	}
	call.FamilyCallID = newCallID()
	if err := s.budget.Reserve(ctx, call.FamilyCallID); err != nil {
		return false, err
	}
	if err := s.store.SaveCall(ctx, call); err != nil {
		return false, fmt.Errorf("save call: %w", err)
	}
	return true, nil
}

// CancelFamily gives those minutes back.
func (s *CallService) CancelFamily(ctx context.Context, finder domain.CallID) error {
	call, err := s.store.Call(ctx, finder)
	if apperror.CodeOf(err) == apperror.CodeNotFound {
		return nil
	}
	if err != nil {
		return fmt.Errorf("load call: %w", err)
	}
	if call.FamilyCallID == "" {
		return nil
	}
	return s.budget.Settle(ctx, call.FamilyCallID, 0)
}

// FamilyCall is what the phone company needs to connect a finder to the family.
type FamilyCall struct {
	To        domain.PhoneNumber
	MaxLength time.Duration
}

// CallFamily returns whom to call once the agent has left a finder's call.
func (s *CallService) CallFamily(ctx context.Context, providerID string) (FamilyCall, error) {
	call, search, err := s.finder(ctx, providerID)
	if err != nil {
		return FamilyCall{}, err
	}
	return FamilyCall{To: search.Family.Phone, MaxLength: s.budget.Left(call)}, nil
}

// FamilySearch returns the search a relative who has just picked up is part of.
func (s *CallService) FamilySearch(ctx context.Context, providerID string) (domain.Search, error) {
	_, search, err := s.finder(ctx, providerID)
	return search, err
}

// FamilyJoined records that a relative is now talking to the finder.
func (s *CallService) FamilyJoined(ctx context.Context, providerID string) error {
	call, search, err := s.finder(ctx, providerID)
	if err != nil {
		return err
	}
	call.FamilyJoined = true
	if err := s.store.SaveCall(ctx, call); err != nil {
		return fmt.Errorf("save call: %w", err)
	}
	return s.events.Publish(ctx, search.ID, event.FamilyJoined{CallID: call.ID, Name: search.Family.Name})
}

// FamilyLeft records how long the family's side lasted. It returns false if they
// never talked, for example because voicemail answered.
func (s *CallService) FamilyLeft(ctx context.Context, providerID string, lasted time.Duration) (talked bool, err error) {
	call, _, err := s.finder(ctx, providerID)
	if err != nil {
		return false, err
	}
	return call.FamilyJoined, s.budget.Settle(ctx, call.FamilyCallID, lasted)
}

// finder loads a call that was prepared for the family.
func (s *CallService) finder(ctx context.Context, providerID string) (domain.Call, domain.Search, error) {
	call, found, err := s.store.CallByProvider(ctx, providerID)
	if err != nil {
		return domain.Call{}, domain.Search{}, fmt.Errorf("find call: %w", err)
	}
	if !found || call.FamilyCallID == "" {
		return domain.Call{}, domain.Search{}, apperror.New(apperror.CodeNotFound, "This call has no family to connect.")
	}
	search, err := s.store.Search(ctx, call.SearchID)
	if err != nil {
		return domain.Call{}, domain.Search{}, fmt.Errorf("load search: %w", err)
	}
	if search.Family == nil {
		return domain.Call{}, domain.Search{}, apperror.New(apperror.CodeNotFound, "This search has no family contact.")
	}
	return call, search, nil
}
