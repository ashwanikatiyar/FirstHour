package service_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/domain"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/drill"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/event"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/repository/memory"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/service"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/apperror"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/signer"
)

const perCall = 5 * time.Minute

func budget(enabled bool, daily, total int) *service.BudgetService {
	return service.NewBudgetService(memory.NewStore(), enabled, domain.UsageLimits{Daily: daily, Total: total}, perCall)
}

func reserved(t *testing.T, b *service.BudgetService, call domain.CallID) bool {
	t.Helper()
	err := b.Reserve(t.Context(), call)
	if err != nil && apperror.CodeOf(err) != apperror.CodeUnavailable {
		t.Fatalf("Reserve() error = %v", err)
	}
	return err == nil
}

func TestBudgetStopsAtTheDailyAndTotalLimits(t *testing.T) {
	synctest.Test(t, func(t *testing.T) { // starts at midnight UTC
		b := budget(true, 10, 12)
		if !reserved(t, b, "a") || !reserved(t, b, "b") || reserved(t, b, "c") {
			t.Error("want two calls of five minutes in a day of ten, and no third")
		}
		for call, lasted := range map[domain.CallID]time.Duration{"a": 61 * time.Second, "b": 0} {
			if err := b.Settle(t.Context(), call, lasted); err != nil {
				t.Fatal(err)
			}
		}
		if !reserved(t, b, "d") { // 2 used, 5 more
			t.Error("unused minutes were not given back")
		}
		time.Sleep(24 * time.Hour)
		if !reserved(t, b, "e") || reserved(t, b, "f") {
			t.Error("want one more call on the next day, then the total limit")
		}
	})
}

func TestSettlingNeverRaisesTheCount(t *testing.T) {
	b := budget(true, 6, 6)
	if !reserved(t, b, "a") {
		t.Fatal("the first call was refused")
	}
	for _, lasted := range []time.Duration{0, time.Hour} {
		if err := b.Settle(t.Context(), "a", lasted); err != nil {
			t.Fatal(err)
		}
	}
	if !reserved(t, b, "b") {
		t.Error("a late report raised the count")
	}
}

func TestCallsAtTheSameMomentCannotPassTheLimit(t *testing.T) {
	b := budget(true, 20, 20)
	var taken sync.Map
	var callers sync.WaitGroup
	for i := range 50 {
		callers.Go(func() {
			if b.Reserve(context.Background(), domain.CallID(fmt.Sprint("call_", i))) == nil {
				taken.Store(i, true)
			}
		})
	}
	callers.Wait()
	count := 0
	taken.Range(func(any, any) bool { count++; return true })
	if count != 4 {
		t.Errorf("%d calls were taken, want 4", count)
	}
}

type brokenStore struct{ service.UsageStore }

func (brokenStore) Reserve(context.Context, domain.Usage, domain.UsageLimits) (bool, error) {
	return false, errors.New("no database")
}

func TestNoCallsWhenSwitchedOffOrUncounted(t *testing.T) {
	if reserved(t, budget(false, 100, 100), "a") {
		t.Error("a call was taken while calls are switched off")
	}
	if reserved(t, service.NewBudgetService(brokenStore{}, true, domain.UsageLimits{Daily: 100, Total: 100}, perCall), "a") {
		t.Error("a call was taken although the minutes could not be counted")
	}
}

// fakeDialer records who was called.
type fakeDialer struct {
	mu   sync.Mutex
	to   []string
	when []time.Time
	err  error
}

func (d *fakeDialer) Dial(_ context.Context, id domain.CallID, to domain.PhoneNumber) (string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.to, d.when = append(d.to, to.E164()), append(d.when, time.Now())
	return "CA-" + string(id), d.err
}

func callService(t *testing.T, dialer service.Dialer, daily int, numbers ...string) *service.CallService {
	t.Helper()
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	store, bus := memory.NewStore(), event.NewMemoryBus(log, 100)
	t.Cleanup(bus.Close)
	var neighbors []domain.PhoneNumber
	for _, text := range numbers {
		number, ok := domain.ParsePhoneNumber(text)
		if !ok {
			t.Fatalf("bad number %q", text)
		}
		neighbors = append(neighbors, number)
	}
	limits := domain.UsageLimits{Daily: daily, Total: daily}
	return service.NewCallService(log, store,
		service.NewDrillService(log, store, bus, drill.Walter, service.DrillLimits{OpenFor: 15 * time.Minute, KeepFor: 30 * time.Minute, Most: 10}), dialer,
		service.NewBudgetService(store, true, limits, perCall), signer.New(), bus, nil, neighbors)
}

// answer takes a call from somebody without a code.
func answer(t *testing.T, calls *service.CallService) domain.Call {
	t.Helper()
	if _, err := calls.Answer(t.Context(), "CA-1", domain.PhoneNumber{}); err != nil {
		t.Fatal(err)
	}
	call, err := calls.Choose(t.Context(), "CA-1", "")
	if err != nil {
		t.Fatal(err)
	}
	return call
}

func TestNeighborsAreCalledOneSecondApartUntilMinutesRunOut(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		dialer := &fakeDialer{}
		calls := callService(t, dialer, 15, "+18165550111", "+18165550112", "+18165550113")
		answer(t, calls)
		calls.Wait()
		if len(dialer.to) != 2 { // the caller took five of the fifteen minutes
			t.Fatalf("%d neighbors were called, want 2", len(dialer.to))
		}
		if gap := dialer.when[1].Sub(dialer.when[0]); gap < time.Second {
			t.Errorf("calls were %v apart, want at least a second", gap)
		}
	})
}

func TestALineCannotTakeAnotherCall(t *testing.T) {
	calls := callService(t, &fakeDialer{}, 100)
	call := answer(t, calls)
	if _, _, err := calls.Connect(t.Context(), call.ID, "CA-2"); apperror.CodeOf(err) != apperror.CodeForbidden {
		t.Errorf("Connect() error = %v, want forbidden", err)
	}
	if _, search, err := calls.Connect(t.Context(), call.ID, "CA-1"); err != nil || search.ID != call.SearchID {
		t.Errorf("Connect() = %v, %v", search.ID, err)
	}
}

func TestStoppingTheServerStopsDialing(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		dialer := &fakeDialer{}
		calls := callService(t, dialer, 100, "+18165550111", "+18165550112", "+18165550113")
		answer(t, calls)
		time.Sleep(time.Millisecond) // the first neighbor is being called
		calls.Close()
		if len(dialer.to) != 1 {
			t.Errorf("%d neighbors were called, want 1", len(dialer.to))
		}
	})
}

func TestAFinishedCallIsForgotten(t *testing.T) {
	calls := callService(t, &fakeDialer{}, 100)
	call := answer(t, calls)
	if err := calls.Finished(t.Context(), "CA-1", time.Minute); err != nil {
		t.Fatal(err)
	}
	if _, _, err := calls.Connect(t.Context(), call.ID, "CA-1"); apperror.CodeOf(err) != apperror.CodeNotFound {
		t.Errorf("Connect() error = %v, want not found", err)
	}
}
