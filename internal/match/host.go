package match

import (
	"context"
	"errors"
)

// Host owns a Match on one goroutine. Every request is a function run on that
// goroutine, one at a time, so the match needs no locks and requests are
// applied in the order they arrive. The host never waits on a caller: each
// reply is ready before the request returns.
type Host struct {
	reqs chan func(*Match)
	done chan struct{}
}

// ErrClosed is returned once the host has stopped.
var ErrClosed = errors.New("match closed")

// Run starts the goroutine that owns m. It stops when ctx is cancelled.
func Run(ctx context.Context, m *Match) *Host {
	h := &Host{reqs: make(chan func(*Match)), done: make(chan struct{})}
	go func() {
		defer close(h.done)
		for {
			select {
			case <-ctx.Done():
				return
			case fn := <-h.reqs:
				fn(m)
			}
		}
	}()
	return h
}

// Done is closed when the host has stopped.
func (h *Host) Done() <-chan struct{} { return h.done }

func (h *Host) call(ctx context.Context, fn func(*Match)) error {
	ran := make(chan struct{})
	select {
	case h.reqs <- func(m *Match) { fn(m); close(ran) }:
	case <-h.done:
		return ErrClosed
	case <-ctx.Done():
		return ctx.Err()
	}
	<-ran
	return nil
}

// Do asks for an action on behalf of a player.
func (h *Host) Do(ctx context.Context, id PlayerID, a Action) (Result, error) {
	var r Result
	err := h.call(ctx, func(m *Match) { r = m.Do(id, a) })
	return r, err
}

// Joined tells the other players that a player has connected (again).
func (h *Host) Joined(ctx context.Context, id PlayerID, again bool) error {
	var jerr error
	if err := h.call(ctx, func(m *Match) { jerr = m.Joined(id, again) }); err != nil {
		return err
	}
	return jerr
}

// Observe reports what a player can see, with their events after since.
func (h *Host) Observe(ctx context.Context, id PlayerID, since int) (Observation, error) {
	var o Observation
	var oerr error
	if err := h.call(ctx, func(m *Match) { o, oerr = m.Observe(id, since) }); err != nil {
		return Observation{}, err
	}
	return o, oerr
}
