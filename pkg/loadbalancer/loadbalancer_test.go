package loadbalancer

import (
	"testing"

	"github.com/wesleyskap/palantir-proxy/pkg/router"
)

func TestRoundRobinBalancer(t *testing.T) {
	t1, _ := router.NewTarget("http://127.0.0.1:8001", 1)
	t2, _ := router.NewTarget("http://127.0.0.1:8002", 1)
	targets := []*router.Target{t1, t2}

	lb := NewRoundRobinBalancer()

	got1, err := lb.NextTarget(targets)
	if err != nil || got1.RawURL != t1.RawURL {
		t.Fatalf("expected t1, got %v, err: %v", got1, err)
	}

	got2, err := lb.NextTarget(targets)
	if err != nil || got2.RawURL != t2.RawURL {
		t.Fatalf("expected t2, got %v, err: %v", got2, err)
	}

	got3, err := lb.NextTarget(targets)
	if err != nil || got3.RawURL != t1.RawURL {
		t.Fatalf("expected round robin wrap to t1, got %v", got3)
	}
}

func TestWeightedRoundRobin(t *testing.T) {
	t1, _ := router.NewTarget("http://127.0.0.1:8001", 3)
	t2, _ := router.NewTarget("http://127.0.0.1:8002", 1)
	targets := []*router.Target{t1, t2}

	w := NewWeightedRoundRobin()
	counts := make(map[string]int)

	for i := 0; i < 4; i++ {
		got, err := w.NextTarget(targets)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		counts[got.RawURL]++
	}

	if counts[t1.RawURL] != 3 || counts[t2.RawURL] != 1 {
		t.Errorf("expected 3:1 ratio, got %v", counts)
	}
}

func TestLeastConn(t *testing.T) {
	t1, _ := router.NewTarget("http://127.0.0.1:8001", 1)
	t2, _ := router.NewTarget("http://127.0.0.1:8002", 1)
	targets := []*router.Target{t1, t2}

	lc := NewLeastConn()
	lc.Acquire(t1.RawURL)

	selected, err := lc.NextTarget(targets)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if selected.RawURL != t2.RawURL {
		t.Errorf("expected t2 with 0 connections, got %s", selected.RawURL)
	}

	lc.Release(t1.RawURL)
}
