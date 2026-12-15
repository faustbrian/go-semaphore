package comparison_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/faustbrian/go-semaphore/v2"
	xsemaphore "golang.org/x/sync/semaphore"
)

func TestReferenceBehaviorDifferences(t *testing.T) {
	t.Parallel()

	ours, err := semaphore.New(semaphore.Config{Capacity: 1})
	if err != nil {
		t.Fatal(err)
	}
	if permit, acquired, err := ours.TryAcquire(0); permit != nil || acquired || !errors.Is(err, semaphore.ErrInvalidWeight) {
		t.Fatalf("semaphore TryAcquire(0) = %v, %t, %v", permit, acquired, err)
	}

	reference := xsemaphore.NewWeighted(1)
	if !reference.TryAcquire(0) {
		t.Fatal("x/sync v0.23.0 rejected its documented zero-weight operation")
	}
	reference.Release(0)

	if permit, err := ours.Acquire(testContext(t), 2); permit != nil || !errors.Is(err, semaphore.ErrOversize) {
		t.Fatalf("semaphore Acquire(2) = %v, %v", permit, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := reference.Acquire(ctx, 2); !errors.Is(err, context.Canceled) {
		t.Fatalf("x/sync oversized Acquire() error = %v", err)
	}
}

func testContext(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	t.Cleanup(cancel)
	return ctx
}
