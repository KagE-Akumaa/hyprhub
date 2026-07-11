// Package scheduler responsible for scheduling modules
package scheduler

import (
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
func updateModule(wg *sync.WaitGroup, module module.Module) {
	// Step 3 use defer to decrement the counter
	defer wg.Done()

	if err := module.Update(); err != nil {
		fmt.Printf("module update failed: %v\n", err)
	}
}
func (s *Scheduler) updateAll() {

	// Need to run the modules

	var wg sync.WaitGroup

	for _, module := range s.modules {
		// Step 1 Increment the counter
		wg.Add(1)

		// Step 2 Define the function
		go updateModule(&wg, module)
	}

	// Step 4 Wait for the counter to reach 0
	wg.Wait()
}
func (s *Scheduler) Run() {
	// update all modules on initialization
	s.updateAll()

	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	for range ticker.C {
		s.updateAll()
	}

}
