package service_test

import (
	"testing"
	"testing/synctest"
	"time"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/event"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/service"
)

func TestAViewerMayArriveBeforeTheFirstEvent(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		timeline := service.NewTimeline()
		var seen []int64
		followed := make(chan bool, 1)
		go func() {
			found, _ := timeline.Follow(t.Context(), "srch_1", 0, func(e event.Event) error {
				seen = append(seen, e.Sequence)
				return nil
			})
			followed <- found
		}()
		time.Sleep(time.Second)
		for i, payload := range []event.Payload{event.SearchStarted{}, event.CallStarted{}, event.SearchClosed{}} {
			if err := timeline.Handle(t.Context(), event.Event{SearchID: "srch_1", Sequence: int64(i + 1), Payload: payload}); err != nil {
				t.Fatal(err)
			}
			synctest.Wait()
		}
		if found := <-followed; !found || len(seen) != 3 {
			t.Errorf("found %v, saw %v; want all three events", found, seen)
		}
		if found, err := timeline.Follow(t.Context(), "unknown", 0, nil); found || err != nil {
			t.Errorf("Follow(unknown) = %v, %v", found, err)
		}
	})
}
