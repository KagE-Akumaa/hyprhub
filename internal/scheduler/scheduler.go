// Package scheduler responsible for scheduling modules
package scheduler

import (
	"context"
	"errors"
	"fmt"
	"hyprhub/internal/module"
	"sync"
	"time"
)

type Scheduler struct {
	modules  []module.Module
	interval time.Duration
}

func NewScheduler(modules []module.Module, interval time.Duration) *Scheduler {
	return &Scheduler{
		modules:  modules,
		interval: interval,
	}
}

func updateModule(ctx context.Context, wg *sync.WaitGroup, m module.Module) {
	defer wg.Done()
	if ctx.Err() != nil {
		return
	}
	if err := m.Update(ctx); err != nil && !errors.Is(err, ctx.Err()) {
		fmt.Printf("module update failed: %v\n", err)
	}
}

func (s *Scheduler) updateAll(ctx context.Context) {
	var wg sync.WaitGroup
	for _, m := range s.modules {
		if ctx.Err() != nil {
			break
		}
		wg.Add(1)
		go updateModule(ctx, &wg, m)
	}
	wg.Wait()
}

func (s *Scheduler) Run(ctx context.Context) {
	if ctx.Err() != nil {
		return
	}
	s.updateAll(ctx)

	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.updateAll(ctx)
		}
	}
}
