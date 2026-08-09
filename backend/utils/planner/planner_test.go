package planner

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

func TestRunRespectsDependencyOrder(t *testing.T) {
	var mu sync.Mutex
	var order []string
	record := func(name string) TaskFunc {
		return func(ctx context.Context) error {
			mu.Lock()
			order = append(order, name)
			mu.Unlock()
			return nil
		}
	}

	p := New()
	p.Add("a", nil, record("a"))
	p.Add("b", nil, record("b"))
	p.Add("c", []string{"a", "b"}, record("c"))

	if err := p.Run(context.Background()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(order) != 3 || order[2] != "c" {
		t.Fatalf("expected c to run last, got order %v", order)
	}
}

func TestRunIgnoresUnknownDeps(t *testing.T) {
	p := New()
	ran := false
	p.Add("only", []string{"never-added"}, func(ctx context.Context) error {
		ran = true
		return nil
	})

	done := make(chan error, 1)
	go func() { done <- p.Run(context.Background()) }()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !ran {
			t.Fatal("task never ran")
		}
	case <-time.After(time.Second):
		t.Fatal("Run deadlocked on an unregistered dependency")
	}
}

func TestRunCollectsFirstErrorButRunsAllTasks(t *testing.T) {
	var mu sync.Mutex
	ranCount := 0
	track := func(err error) TaskFunc {
		return func(ctx context.Context) error {
			mu.Lock()
			ranCount++
			mu.Unlock()
			return err
		}
	}

	p := New()
	p.Add("ok1", nil, track(nil))
	p.Add("fails", nil, track(errors.New("boom")))
	p.Add("ok2", nil, track(nil))

	err := p.Run(context.Background())
	if err == nil {
		t.Fatal("expected an error")
	}
	if ranCount != 3 {
		t.Fatalf("expected all 3 tasks to run, got %d", ranCount)
	}
}
