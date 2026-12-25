package service

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/constants"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/domain"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/apperror"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/id"
)

// CallStore is what the call service needs to remember.
type CallStore interface {
	Search(ctx context.Context, id domain.SearchID) (domain.Search, error)
	SaveCall(ctx context.Context, call domain.Call) error
	Call(ctx context.Context, id domain.CallID) (domain.Call, error)
	CallByProvider(ctx context.Context, providerID string) (domain.Call, bool, error)
}

// Dialer places a call. It returns the phone company's name for it as soon as
// the call is on its way, not once somebody answers.
type Dialer interface {
	Dial(ctx context.Context, callID domain.CallID, to domain.PhoneNumber) (providerID string, err error)
}

// CallService connects phone calls to searches.
type CallService struct {
	log    *slog.Logger
	store  CallStore
	drills *DrillService
	dialer Dialer
	budget *BudgetService
	// neighbors are the only numbers that may ever be dialed.
	neighbors []domain.PhoneNumber

	answering sync.Mutex // the phone company may announce one call twice
	dialing   sync.WaitGroup
}

// NewCallService builds the service. Every number in neighbors must have agreed
// to be called.
func NewCallService(log *slog.Logger, store CallStore, drills *DrillService, dialer Dialer, budget *BudgetService, neighbors []domain.PhoneNumber) *CallService {
	return &CallService{log: log, store: store, drills: drills, dialer: dialer, budget: budget, neighbors: neighbors}
}

// Answer accepts an incoming call. It belongs to no search until the caller has
// chosen one.
func (s *CallService) Answer(ctx context.Context, providerID string) error {
	s.answering.Lock()
	defer s.answering.Unlock()

	_, known, err := s.store.CallByProvider(ctx, providerID)
	if err != nil {
		return fmt.Errorf("find call: %w", err)
	}
	if known {
		return nil
	}
	call := domain.Call{ID: newCallID(), Direction: domain.DirectionInbound, ProviderID: providerID, CreatedAt: time.Now()}
	if err := s.budget.Reserve(ctx, call.ID); err != nil {
		return err
	}
	if err := s.store.SaveCall(ctx, call); err != nil {
		return fmt.Errorf("save call: %w", err)
	}
	return nil
}

// Choose connects a call to the drill with this code, or starts one if the
// caller has none. It fails with CodeNotFound if the code is wrong.
func (s *CallService) Choose(ctx context.Context, providerID, code string) (domain.Call, error) {
	s.answering.Lock()
	defer s.answering.Unlock()

	call, known, err := s.store.CallByProvider(ctx, providerID)
	if err != nil {
		return domain.Call{}, fmt.Errorf("find call: %w", err)
	}
	if !known {
		return domain.Call{}, apperror.New(apperror.CodeNotFound, "This call does not exist.")
	}
	if call.SearchID != "" {
		return call, nil
	}
	var drill domain.Drill
	if code != "" {
		drill, err = s.drills.Find(ctx, code)
	} else {
		drill, err = s.ownDrill(ctx)
	}
	if err != nil {
		return domain.Call{}, err
	}
	call.SearchID = drill.SearchID
	if err := s.store.SaveCall(ctx, call); err != nil {
		return domain.Call{}, fmt.Errorf("save call: %w", err)
	}
	return call, nil
}

// ownDrill starts a drill for a caller without a code. Neighbors who agreed are
// called; if there are none, simulated people help.
func (s *CallService) ownDrill(ctx context.Context) (domain.Drill, error) {
	if len(s.neighbors) == 0 {
		return s.drills.Create(ctx, domain.CastHelpers)
	}
	drill, err := s.drills.Create(ctx, domain.CastNobody)
	if err != nil {
		return domain.Drill{}, err
	}
	// The caller must not wait for this, so it outlives their request.
	s.dialing.Go(func() { s.callNeighbors(context.WithoutCancel(ctx), drill.SearchID) })
	return drill, nil
}

// Connect finds the call and search behind a line that has just opened.
func (s *CallService) Connect(ctx context.Context, callID domain.CallID, providerID string) (domain.Call, domain.Search, error) {
	call, err := s.store.Call(ctx, callID)
	if err != nil {
		return domain.Call{}, domain.Search{}, fmt.Errorf("load call: %w", err)
	}
	if call.ProviderID == "" { // answered before the phone company told us its name
		call.ProviderID = providerID
	}
	if call.ProviderID != providerID {
		return domain.Call{}, domain.Search{}, apperror.New(apperror.CodeForbidden, "This line belongs to another call.")
	}
	search, err := s.store.Search(ctx, call.SearchID)
	if err != nil {
		return domain.Call{}, domain.Search{}, fmt.Errorf("load search: %w", err)
	}
	return call, search, nil
}

// Left records that a call's line has closed. The phone company's own report
// follows and may lower the minutes.
func (s *CallService) Left(ctx context.Context, call domain.Call) error {
	return s.budget.Settle(ctx, call.ID, time.Since(call.CreatedAt))
}

// Finished records how long the phone company says a call lasted. It is zero if
// nobody answered.
func (s *CallService) Finished(ctx context.Context, providerID string, lasted time.Duration) error {
	call, found, err := s.store.CallByProvider(ctx, providerID)
	if err != nil {
		return fmt.Errorf("find call: %w", err)
	}
	if !found {
		return apperror.New(apperror.CodeNotFound, "This call does not exist.")
	}
	return s.budget.Settle(ctx, call.ID, lasted)
}

// Wait returns once no more numbers are being dialed.
func (s *CallService) Wait() { s.dialing.Wait() }

// callNeighbors dials everyone in turn. One number that fails does not stop the
// others.
func (s *CallService) callNeighbors(ctx context.Context, searchID domain.SearchID) {
	for i, number := range s.neighbors {
		if i > 0 {
			time.Sleep(constants.OutreachPause)
		}
		if err := s.dial(ctx, searchID, number); err != nil {
			s.log.ErrorContext(ctx, "could not call a neighbor", slog.Any("number", number), slog.Any(constants.LogKeyError, err))
			if apperror.CodeOf(err) == apperror.CodeUnavailable {
				return // no minutes are left for anyone else either
			}
		}
	}
}

func (s *CallService) dial(ctx context.Context, searchID domain.SearchID, number domain.PhoneNumber) error {
	call := domain.Call{ID: newCallID(), SearchID: searchID, Direction: domain.DirectionOutbound, CreatedAt: time.Now()}
	if err := s.budget.Reserve(ctx, call.ID); err != nil {
		return err
	}
	if err := s.store.SaveCall(ctx, call); err != nil {
		return fmt.Errorf("save call: %w", err)
	}
	providerID, err := s.dialer.Dial(ctx, call.ID, number)
	if err != nil {
		// The minutes stay set aside, because a request that seems to fail may
		// still have rung the phone.
		return fmt.Errorf("dial: %w", err)
	}
	call.ProviderID = providerID
	return s.store.SaveCall(ctx, call)
}

func newCallID() domain.CallID { return domain.CallID(id.New(constants.IDPrefixCall)) }
