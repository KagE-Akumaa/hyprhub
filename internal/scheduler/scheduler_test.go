package scheduler

import (
	"context"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"hyprhub/internal/module"
)

type fakeModule struct {
	calls    atomic.Int32
	started  chan struct{}
	finished chan struct{}
}

func (m *fakeModule) Update(ctx context.Context) error {
	if m.calls.Add(1) == 1 && m.started != nil {
		close(m.started)
		<-ctx.Done()
		// Simulate cleanup so an early return from Run is observable.
		time.Sleep(time.Second)
		close(m.finished)
	}
	return ctx.Err()
}

func runScheduler(ctx context.Context, m *fakeModule) <-chan struct{} {
	done := make(chan struct{})
	s := NewScheduler([]module.Module{m}, time.Second)
	go func() {
		s.Run(ctx)
		close(done)
	}()
	return done
}

func waitFor(t *testing.T, ch <-chan struct{}, event string) {
	t.Helper()
	select {
	case <-ch:
	case <-time.After(2 * time.Second):
		t.Fatalf("timed out waiting for %s", event)
	}
}

func TestRunAlreadyCanceled(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		m := &fakeModule{}
		waitFor(t, runScheduler(ctx, m), "scheduler exit")
		if got := m.calls.Load(); got != 0 {
			t.Fatalf("updates = %d, want 0", got)
		}
	})
}

func TestRunCancelBetweenUpdates(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		m := &fakeModule{}
		done := runScheduler(ctx, m)
		synctest.Wait()
		if got := m.calls.Load(); got != 1 {
			t.Fatalf("initial updates = %d, want 1", got)
		}
		time.Sleep(time.Second)
		synctest.Wait()
		if got := m.calls.Load(); got != 2 {
			t.Fatalf("updates after first tick = %d, want 2", got)
		}
		cancel()
		waitFor(t, done, "scheduler exit")
		time.Sleep(3 * time.Second)
		if got := m.calls.Load(); got != 2 {
			t.Fatalf("updates after shutdown = %d, want 2", got)
		}
	})
}

func TestRunCancelDuringUpdate(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		m := &fakeModule{started: make(chan struct{}), finished: make(chan struct{})}
		done := runScheduler(ctx, m)
		waitFor(t, m.started, "worker start")
		cancel()
		waitFor(t, done, "scheduler exit")
		select {
		case <-m.finished:
		default:
			t.Fatal("Run returned before worker finished")
		}
		if got := m.calls.Load(); got != 1 {
			t.Fatalf("updates = %d, want 1", got)
		}
	})
}
