package booking

import (
	"sync"
	"sync/atomic"
	"testing"

	"github.com/google/uuid"
)

// go test ./... -v to run
// add flag -count=1 to remove cache
// add -race to detect race condition
func TestConcurrentBooking_ExactlyOneWins(t *testing.T) {
	store := NewConcurrentStore()
	svc := newService(store)

	const numGoroutines = 100_000 //100k users booking at same time, a single seat

	var (
		success  atomic.Int64
		failures atomic.Int64
		wg       sync.WaitGroup
	)
	wg.Add(numGoroutines)
	for i := range numGoroutines {
		go func(userNum int) {
			defer wg.Done()

			err := svc.Book(Booking{
				MovieID: "screen-1",
				SeatID:  "A1",
				UserID:  uuid.New().String(),
			})

			if err == nil {
				success.Add(1)
			} else {
				failures.Add(1)
			}
		}(i)
	}
	wg.Wait()

	if got := success.Load(); got != 1 {
		t.Errorf("expected exactly 1 success, got %d", got)
	}
	if got := failures.Load(); got != int64(numGoroutines-1) {
		t.Errorf("expected %d failures, got %d", numGoroutines-1, got)
	}
}
