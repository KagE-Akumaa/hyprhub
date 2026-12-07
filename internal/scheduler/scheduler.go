// Package scheduler responsible for scheduling modules
package scheduler

import (
	"context"
	"errors"
	"fmt"
	"hyprhub/internal/module"
	"io"
	"os"
	"runtime/debug"
	"sync"
	"time"
)

var ErrInvalidInterval = errors.New("scheduler interval must be positive")

type Scheduler struct {
	modules  []module.Module
	interval time.Duration
	out      io.Writer
	outMu    sync.Mutex
}

func NewScheduler(modules []module.Module, interval time.Duration) (*Scheduler, error) {
	if interval <= 0 {
		return nil, fmt.Errorf("%w: %v", ErrInvalidInterval, interval)
	}

	return &Scheduler{
		modules:  modules,
		interval: interval,
		out:      os.Stdout,
	}, nil
}

func (s *Scheduler) logf(format string, args ...any) {
	s.outMu.Lock()
	defer s.outMu.Unlock()

	out := s.out
	if out == nil {
		out = os.Stdout
	}
	_, _ = fmt.Fprintf(out, format, args...)
}

func (s *Scheduler) updateModule(wg *sync.WaitGroup, m module.Module) {
	// Step 3 use defer to decrement the counter
	defer wg.Done()
	defer func() {
		if r := recover(); r != nil {
			s.logf("module update panicked (%T): %v\n%s", m, r, debug.Stack())
		}
	}()

	if m == nil {
		s.logf("module update failed: nil module\n")
		return
	}

	if err := m.Update(); err != nil {
		s.logf("module update failed: %v\n", err)
	}
}

func (s *Scheduler) updateAll() {
	// Need to run the modules
	var wg sync.WaitGroup

	for _, m := range s.modules {
		// Step 1 Increment the counter
		wg.Add(1)

		// Step 2 Define the function
		go s.updateModule(&wg, m)
	}

	// Step 4 Wait for the counter to reach 0
	wg.Wait()
}

func (s *Scheduler) Run() error {
	return s.run(context.Background())
}

func (s *Scheduler) run(ctx context.Context) error {
	if s.interval <= 0 {
		return fmt.Errorf("%w: %v", ErrInvalidInterval, s.interval)
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	// update all modules on initialization
	s.updateAll()

	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			if err := ctx.Err(); err != nil {
				return err
			}
			s.updateAll()
		}
	}
}
