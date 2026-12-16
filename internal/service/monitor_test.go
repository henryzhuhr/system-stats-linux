package service

import (
	"context"
	"sync"
	"testing"
	"time"
)

func TestHistory(t *testing.T) {
	m, err := New("/", time.Second*5, time.Hour, []string{"cpu"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	for i := 800; i >= 0; i-- {
		at := now.Add(-time.Duration(i) * 5 * time.Second)
		m.record(Snapshot{At: at, Modules: map[string]Status{"cpu": {at, "ok"}}})
	}
	p, err := m.History("cpu", time.Time{}, time.Time{})
	if err != nil || len(p) != 720 {
		t.Fatal(len(p), err)
	}
	p, err = m.History("cpu", now.Add(-time.Second*5), now)
	if err != nil || len(p) != 1 || !p[0].At.Equal(now.Add(-5*time.Second)) {
		t.Fatal(p, err)
	}
}

func TestIsolation(t *testing.T) {
	m, err := New("/", 100*time.Millisecond, time.Second, []string{"memory", "cpu"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	wait := make(chan struct{})
	defer close(wait)
	m.workers["cpu"] = worker{func(context.Context) (any, error) { <-wait; return nil, nil }, make(chan struct{}, 1)}
	m.workers["memory"] = worker{func(context.Context) (any, error) { return 1, nil }, make(chan struct{}, 1)}
	var wg sync.WaitGroup
	wg.Go(func() {
		for range 500 {
			m.Latest()
			_, _ = m.History("memory", time.Time{}, time.Time{})
		}
	})
	for range 2 {
		m.Sample()
		s, _ := m.Latest()
		if s.Modules["cpu"].State != "timeout" || s.Data["memory"] != 1 {
			t.Fatal(s)
		}
	}
	wg.Wait()
}
