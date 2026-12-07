package scheduler

import (
	"bytes"
	"context"
	"errors"
	"hyprhub/internal/module"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type healthyModule struct {
	calls  atomic.Int32
	onCall func(count int32)
}

func (m *healthyModule) Update() error {
	count := m.calls.Add(1)
	if m.onCall != nil {
		m.onCall(count)
	}
	return nil
}

type erroringModule struct {
	calls atomic.Int32
	err   error
}

func (m *erroringModule) Update() error {
	m.calls.Add(1)
	return m.err
}

type panickingModule struct {
	calls atomic.Int32
	value any
}

func (m *panickingModule) Update() error {
	m.calls.Add(1)
	panic(m.value)
}

func TestNewScheduler_InvalidInterval(t *testing.T) {
	tests := []struct {
		name     string
		interval time.Duration
	}{
		{
			name:     "zero interval",
			interval: 0,
		},
		{
			name:     "negative nanosecond",
			interval: -1 * time.Nanosecond,
		},
		{
			name:     "negative seconds",
			interval: -3 * time.Second,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sched, err := NewScheduler(nil, tt.interval)
			if sched != nil {
				t.Errorf("NewScheduler() = %#v, want nil", sched)
			}
			if !errors.Is(err, ErrInvalidInterval) {
				t.Fatalf("NewScheduler() error = %v, want %v", err, ErrInvalidInterval)
			}
		})
	}
}

func TestSchedulerRun_InvalidInterval(t *testing.T) {
	tests := []struct {
		name     string
		interval time.Duration
	}{
		{
			name:     "zero interval",
			interval: 0,
		},
		{
			name:     "negative nanosecond",
			interval: -1 * time.Nanosecond,
		},
		{
			name:     "negative seconds",
			interval: -3 * time.Second,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			healthy := &healthyModule{}
			sched := &Scheduler{
				modules:  []module.Module{healthy},
				interval: tt.interval,
			}

			err := sched.Run()
			if !errors.Is(err, ErrInvalidInterval) {
				t.Fatalf("Run() error = %v, want %v", err, ErrInvalidInterval)
			}
			if got := healthy.calls.Load(); got != 0 {
				t.Errorf("module Update() calls = %d, want 0", got)
			}
		})
	}
}

func TestSchedulerUpdateAll_RecoversModulePanicAndContinues(t *testing.T) {
	panicker := &panickingModule{value: "boom"}
	errMod := &erroringModule{err: errors.New("network timeout")}
	healthy := &healthyModule{}

	var buf bytes.Buffer
	sched, err := NewScheduler([]module.Module{panicker, errMod, healthy}, time.Second)
	if err != nil {
		t.Fatalf("NewScheduler() error = %v", err)
	}
	sched.out = &buf

	sched.updateAll()

	if got := panicker.calls.Load(); got != 1 {
		t.Errorf("panicking module calls = %d, want 1", got)
	}
	if got := errMod.calls.Load(); got != 1 {
		t.Errorf("erroring module calls = %d, want 1", got)
	}
	if got := healthy.calls.Load(); got != 1 {
		t.Errorf("healthy module calls = %d, want 1", got)
	}

	output := buf.String()
	for _, want := range []string{
		"module update panicked (*scheduler.panickingModule): boom",
		"goroutine ",
		"(*panickingModule).Update",
		"module update failed: network timeout\n",
	} {
		if !strings.Contains(output, want) {
			t.Errorf("output missing %q\ngot:\n%s", want, output)
		}
	}
}

func TestSchedulerRun_ContinuesAcrossTicksAfterPanicAndError(t *testing.T) {
	const wantRuns = 3

	reached := make(chan struct{})
	panicker := &panickingModule{value: "tick panic"}
	errMod := &erroringModule{err: errors.New("temporary failure")}
	healthy := &healthyModule{
		onCall: func(count int32) {
			if count == wantRuns {
				close(reached)
			}
		},
	}

	var buf bytes.Buffer
	sched, err := NewScheduler([]module.Module{panicker, errMod, healthy}, 10*time.Millisecond)
	if err != nil {
		t.Fatalf("NewScheduler() error = %v", err)
	}
	sched.out = &buf

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := make(chan error, 1)
	go func() {
		done <- sched.run(ctx)
	}()

	select {
	case <-reached:
		cancel()
	case <-time.After(2 * time.Second):
		cancel()
		t.Fatalf("timed out waiting for %d healthy module executions (got %d)", wantRuns, healthy.calls.Load())
	}

	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("run() error = %v, want %v", err, context.Canceled)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for run() to stop after cancellation")
	}

	if got := healthy.calls.Load(); got < wantRuns {
		t.Errorf("healthy module calls = %d, want at least %d", got, wantRuns)
	}
	if got := panicker.calls.Load(); got < wantRuns {
		t.Errorf("panicking module calls = %d, want at least %d", got, wantRuns)
	}
	if got := errMod.calls.Load(); got < wantRuns {
		t.Errorf("erroring module calls = %d, want at least %d", got, wantRuns)
	}

	output := buf.String()
	for _, want := range []string{
		"module update panicked (*scheduler.panickingModule): tick panic",
		"goroutine ",
		"module update failed: temporary failure\n",
	} {
		if !strings.Contains(output, want) {
			t.Errorf("output missing %q\ngot:\n%s", want, output)
		}
	}
}

func TestSchedulerUpdateAll_NilModuleDoesNotPanic(t *testing.T) {
	healthy := &healthyModule{}

	var buf bytes.Buffer
	sched, err := NewScheduler([]module.Module{nil, healthy}, time.Second)
	if err != nil {
		t.Fatalf("NewScheduler() error = %v", err)
	}
	sched.out = &buf

	sched.updateAll()

	if got := healthy.calls.Load(); got != 1 {
		t.Errorf("healthy module calls = %d, want 1", got)
	}
	if got, want := buf.String(), "module update failed: nil module\n"; !strings.Contains(got, want) {
		t.Errorf("output = %q, want %q", got, want)
	}
}
