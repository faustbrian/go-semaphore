package semaphore_test

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/faustbrian/go-semaphore/v2"
)

type admissionResult struct {
	permit *semaphore.Permit
	err    error
}

func startAdmission(ctx context.Context, acquire func(context.Context, int64) (*semaphore.Permit, error), weight int64) <-chan admissionResult {
	result := make(chan admissionResult, 1)
	go func() {
		permit, err := acquire(ctx, weight)
		result <- admissionResult{permit: permit, err: err}
	}()

	return result
}

func TestAcquireWhenReadyWaitsForQueueSpaceWithoutTakingAPlace(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		sem, err := semaphore.New(semaphore.Config{Capacity: 2, MaxWaiters: 2})
		if err != nil {
			t.Fatal(err)
		}
		held, err := sem.Acquire(t.Context(), 1)
		if err != nil {
			t.Fatal(err)
		}
		first := startAdmission(t.Context(), sem.Acquire, 2)
		synctest.Wait()
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		second := startAdmission(ctx, sem.Acquire, 1)
		synctest.Wait()
		third := startAdmission(t.Context(), sem.AcquireWhenReady, 1)
		synctest.Wait()
		if got := sem.Snapshot(); got.Waiters != 2 || got.Rejections != 0 || got.Acquired != 1 {
			t.Fatalf("full queue = %+v", got)
		}
		if permit, err := sem.Acquire(t.Context(), 1); !errors.Is(err, semaphore.ErrQueueFull) || permit != nil {
			t.Fatalf("ordinary Acquire = %v, %v", permit, err)
		}

		cancel()
		if result := <-second; !errors.Is(result.err, context.Canceled) || result.permit != nil {
			t.Fatalf("canceled follower = %+v", result)
		}
		synctest.Wait()
		if got := sem.Snapshot(); got.Waiters != 2 || got.Acquired != 1 || got.Rejections != 1 {
			t.Fatalf("after follower cancellation = %+v", got)
		}
		if err := held.Release(); err != nil {
			t.Fatal(err)
		}
		head := <-first
		if head.err != nil || head.permit.Weight() != 2 {
			t.Fatalf("head = %+v", head)
		}
		if err := head.permit.Release(); err != nil {
			t.Fatal(err)
		}
		next := <-third
		if next.err != nil || next.permit.Weight() != 1 {
			t.Fatalf("next = %+v", next)
		}
		if err := next.permit.Release(); err != nil {
			t.Fatal(err)
		}
		if got := sem.Snapshot(); got.Acquired != 0 || got.Waiters != 0 || got.Admissions != 3 || got.Cancellations != 1 {
			t.Fatalf("after drain = %+v", got)
		}
	})
}

func TestAcquireWhenReadyRechecksSpaceForEveryCaller(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		sem, err := semaphore.New(semaphore.Config{Capacity: 1, MaxWaiters: 1})
		if err != nil {
			t.Fatal(err)
		}
		held, err := sem.AcquireWhenReady(t.Context(), 1)
		if err != nil {
			t.Fatal(err)
		}
		const sources = 8
		for range sources {
			go func() {
				permit, err := sem.AcquireWhenReady(t.Context(), 1)
				if err != nil {
					t.Errorf("waiting for a permit: %v", err)

					return
				}
				if err := permit.Release(); err != nil {
					t.Errorf("release: %v", err)
				}
			}()
		}
		synctest.Wait()
		if got := sem.Snapshot(); got.Waiters != 1 || got.Acquired != 1 || got.Rejections != 0 {
			t.Fatalf("while saturated = %+v", got)
		}
		if err := held.Release(); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		if got := sem.Snapshot(); got.Admissions != sources+1 || got.Waiters != 0 || got.Acquired != 0 || got.Rejections != 0 {
			t.Fatalf("after release = %+v", got)
		}
	})
}

// fullQueue holds all capacity and parks one caller in the only FIFO place.
// Call it inside synctest so the next arrival must face a full queue.
func fullQueue(t *testing.T) (*semaphore.Semaphore, *semaphore.Permit, <-chan admissionResult) {
	t.Helper()

	sem, err := semaphore.New(semaphore.Config{Capacity: 1, MaxWaiters: 1, EventBuffer: 8})
	if err != nil {
		t.Fatal(err)
	}
	held, err := sem.Acquire(t.Context(), 1)
	if err != nil {
		t.Fatal(err)
	}
	first := startAdmission(t.Context(), sem.Acquire, 1)
	synctest.Wait()

	return sem, held, first
}

func TestAcquireWhenReadyDeadlineDoesNotDisturbTheQueue(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		sem, held, first := fullQueue(t)
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()
		_, err := sem.AcquireWhenReady(ctx, 1)
		if !errors.Is(err, context.DeadlineExceeded) || !errors.Is(err, semaphore.ErrDeadline) {
			t.Fatalf("waiting outside the queue = %v", err)
		}
		got := sem.Snapshot()
		if got.Cancellations != 1 || got.Rejections != 0 || got.Waiters != 1 || got.Acquired != 1 {
			t.Fatalf("after expiry = %+v", got)
		}
		events := sem.DrainEvents().Events
		if len(events) != 3 || events[2].Kind != semaphore.EventCanceled {
			t.Fatalf("events = %+v", events)
		}
		if err := held.Release(); err != nil {
			t.Fatal(err)
		}
		result := <-first
		if result.err != nil {
			t.Fatal(result.err)
		}
		if err := result.permit.Release(); err != nil {
			t.Fatal(err)
		}
	})
}

func TestAcquireWhenReadyCloseWakesBothSidesOfTheQueue(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		sem, held, first := fullQueue(t)
		next := startAdmission(t.Context(), sem.AcquireWhenReady, 1)
		synctest.Wait()
		if err := sem.Close(); err != nil {
			t.Fatal(err)
		}
		for _, caller := range []<-chan admissionResult{first, next} {
			if result := <-caller; !errors.Is(result.err, semaphore.ErrClosed) || result.permit != nil {
				t.Fatalf("closed = %+v", result)
			}
		}
		if got := sem.Snapshot(); !got.Closed || got.Waiters != 0 || got.Acquired != 1 || got.Rejections != 2 {
			t.Fatalf("after close = %+v", got)
		}
		if err := held.Release(); err != nil {
			t.Fatal(err)
		}
		if err := sem.Wait(t.Context()); err != nil {
			t.Fatal(err)
		}
	})
}

func TestAcquireWhenReadyRacesReleaseCancellationAndClose(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		sem, held, first := fullQueue(t)
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		next := startAdmission(ctx, sem.AcquireWhenReady, 1)
		synctest.Wait()
		go cancel()
		go func() {
			if err := sem.Close(); err != nil {
				t.Error(err)
			}
		}()
		if err := held.Release(); err != nil {
			t.Fatal(err)
		}
		for _, caller := range []<-chan admissionResult{first, next} {
			result := <-caller
			if result.err != nil {
				if result.permit != nil || (!errors.Is(result.err, semaphore.ErrClosed) && !errors.Is(result.err, context.Canceled)) {
					t.Fatalf("unsuccessful acquisition = %+v", result)
				}

				continue
			}
			if err := result.permit.Release(); err != nil {
				t.Fatal(err)
			}
		}
		synctest.Wait()
		got := sem.Snapshot()
		if got.Acquired != 0 || got.Waiters != 0 || got.Admissions+got.Cancellations+got.Rejections != 3 {
			t.Fatalf("after shutdown = %+v", got)
		}
	})
}

func TestAcquireWhenReadyRespectsDisabledWaiting(t *testing.T) {
	t.Parallel()

	sem, err := semaphore.New(semaphore.Config{Capacity: 1})
	if err != nil {
		t.Fatal(err)
	}
	held, err := sem.AcquireWhenReady(testContext(t), 1)
	if err != nil {
		t.Fatal(err)
	}
	if permit, err := sem.AcquireWhenReady(testContext(t), 1); !errors.Is(err, semaphore.ErrQueueFull) || permit != nil {
		t.Fatalf("disabled waiting = %v, %v", permit, err)
	}
	if err := held.Release(); err != nil {
		t.Fatal(err)
	}
	if err := sem.Close(); err != nil {
		t.Fatal(err)
	}
}
