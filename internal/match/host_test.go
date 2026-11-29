package match

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"
)

// TestHostSerialisesConcurrentRequests hammers one host from several
// goroutines while the clock moves; run it with -race.
func TestHostSerialisesConcurrentRequests(t *testing.T) {
	clock := NewFakeClock()
	m, err := New(Standard(1), clock)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	h := Run(ctx, m)
	if _, err := h.Do(ctx, You, Action{Kind: Ready}); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for range 6 {
		wg.Go(func() {
			for range 100 {
				if _, err := h.Do(ctx, You, Action{Kind: Search}); err != nil {
					t.Error(err)
					return
				}
				if _, err := h.Observe(ctx, You, 0); err != nil {
					t.Error(err)
					return
				}
			}
		})
	}
	wg.Go(func() {
		for range 200 {
			clock.Advance(time.Second)
		}
	})
	wg.Wait()
	o, err := h.Observe(ctx, You, 0)
	if err != nil {
		t.Fatal(err)
	}
	starts, ends := 0, 0
	for _, e := range o.Events {
		switch {
		case strings.HasPrefix(e.Text, "You start searching"):
			starts++
		case strings.HasPrefix(e.Text, "You search the"):
			ends++
		}
	}
	if d := starts - ends; d < 0 || d > 1 {
		t.Fatalf("%d searches started, %d finished: two ran at once", starts, ends)
	}
}

func TestHostStopsOnCancel(t *testing.T) {
	m, err := New(Standard(1), NewFakeClock())
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	h := Run(ctx, m)
	if _, err := h.Observe(ctx, "nobody", 0); !errors.Is(err, ErrNoPlayer) {
		t.Fatalf("unknown player: %v", err)
	}
	cancel()
	<-h.Done()
	if _, err := h.Do(context.Background(), You, Action{Kind: Ready}); !errors.Is(err, ErrClosed) {
		t.Fatalf("after cancel: %v", err)
	}
}
