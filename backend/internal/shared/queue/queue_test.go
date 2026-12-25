package queue_test

import (
	"errors"
	"slices"
	"sync"
	"testing"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/queue"
)

func TestQueueKeepsOrderAndLimit(t *testing.T) {
	q := queue.New[int](2)
	if q.Put(1) != nil || q.Put(2) != nil {
		t.Fatal("values within the limit must be accepted")
	}
	if err := q.Put(3); !errors.Is(err, queue.ErrFull) {
		t.Errorf("Put() error = %v, want ErrFull", err)
	}
	<-q.Ready()
	if got := q.TakeAll(); !slices.Equal(got, []int{1, 2}) {
		t.Errorf("TakeAll() = %v", got)
	}
}

func TestNothingIsLostWhenClosing(t *testing.T) {
	const writers = 100
	q := queue.New[int](writers)
	var wg sync.WaitGroup
	var mu sync.Mutex
	refused := 0
	for i := range writers {
		wg.Go(func() {
			if errors.Is(q.Put(i), queue.ErrClosed) {
				mu.Lock()
				refused++
				mu.Unlock()
			}
		})
	}
	waiting := len(q.Close())
	wg.Wait()
	if waiting+refused != writers {
		t.Errorf("%d waiting + %d refused, want %d in total", waiting, refused, writers)
	}
}
