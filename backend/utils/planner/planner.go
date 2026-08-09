// Package planner is a small dependency-aware task executor — the
// LangGraph idea (named nodes, edges between them, concurrent execution
// respecting the graph) implemented natively in Go rather than pulling in
// the Python-only LangGraph library. Independent tasks run concurrently;
// a task only starts once every task it depends on has finished.
package planner

import (
	"context"
	"fmt"
	"sync"
)

type TaskFunc func(ctx context.Context) error

type task struct {
	deps []string
	fn   TaskFunc
}

// Planner is not safe for concurrent use while building the plan (Add);
// build it fully on one goroutine, then call Run.
type Planner struct {
	tasks map[string]*task
}

func New() *Planner {
	return &Planner{tasks: make(map[string]*task)}
}

// Add registers a named task and the names of tasks it depends on. deps
// that were never Add-ed are ignored (treated as already satisfied) so
// callers can conditionally add optional dependencies.
func (p *Planner) Add(name string, deps []string, fn TaskFunc) {
	p.tasks[name] = &task{deps: deps, fn: fn}
}

// Run executes every registered task, running independent tasks
// concurrently and blocking dependents until their dependencies finish.
// It returns the first error encountered (as "<task>: <err>"); every
// task still runs to completion regardless of other tasks' errors, since
// research agents are independent and a failure in one shouldn't block
// the others from populating the report.
func (p *Planner) Run(ctx context.Context) error {
	done := make(map[string]chan struct{}, len(p.tasks))
	for name := range p.tasks {
		done[name] = make(chan struct{})
	}

	var wg sync.WaitGroup
	var mu sync.Mutex
	var firstErr error

	for name, t := range p.tasks {
		wg.Add(1)
		go func(name string, t *task) {
			defer wg.Done()
			defer close(done[name])

			for _, dep := range t.deps {
				if ch, ok := done[dep]; ok {
					<-ch
				}
			}

			if err := t.fn(ctx); err != nil {
				mu.Lock()
				if firstErr == nil {
					firstErr = fmt.Errorf("%s: %w", name, err)
				}
				mu.Unlock()
			}
		}(name, t)
	}

	wg.Wait()
	return firstErr
}
