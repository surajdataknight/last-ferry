// Package rival holds the scripted practice rival: a second player that
// plays through the same requests and observations as the terminal.
package rival

import (
	"context"
	"time"

	"github.com/surajdataknight/last-ferry/internal/match"
	"github.com/surajdataknight/last-ferry/internal/town"
)

// Game is the running match as a rival uses it; *match.Host is one.
type Game interface {
	Do(ctx context.Context, id match.PlayerID, a match.Action) (match.Result, error)
	Observe(ctx context.Context, id match.PlayerID, since int) (match.Observation, error)
}

// Practice is a simple, predictable rival for practice matches.
//
// It is told where the relic is hidden and sets off for it when the first
// bell rings, by the quickest way. With the relic it heads for the dock by
// the quickest way, keeping off any entrance it saw a watch prepared on, and
// boards. Once it knows the relic is gone (the hiding place is empty, or it
// saw you carry it) it goes to the dock and watches the entrance at the end
// of the quickest way from where it last knew the relic to be, again and
// again until the ferry sails.
type Practice struct {
	town     *town.Town
	hide     town.RoomID
	ready    bool
	searched bool                   // has searched the hiding place
	gone     bool                   // the relic is out of its hiding place and not ours
	last     town.RoomID            // where the relic was last known to be
	watched  map[town.RoomID]string // entrances it saw a watch prepared on, by room
}

// NewPractice builds a practice rival for a match whose relic is hidden in
// hide.
func NewPractice(hide town.RoomID) *Practice {
	return &Practice{town: town.Port(), hide: hide, last: hide, watched: map[town.RoomID]string{}}
}

// Next is the rival's next request, or nil to wait.
func (b *Practice) Next(o match.Observation) *match.Action {
	switch {
	case o.State == match.Waiting:
		if b.ready {
			return nil
		}
		b.ready = true
		return &match.Action{Kind: match.Ready}
	case o.State == match.Over || o.Aboard:
		return nil
	}
	b.notice(o)
	if o.Doing != nil {
		return nil
	}
	switch {
	case o.Carrying && o.Room.ID == town.Dock:
		return &match.Action{Kind: match.Board}
	case o.Carrying:
		return b.walk(o, town.Dock, true)
	case b.gone:
		return b.hunt(o)
	case o.Clock < o.Bells[0]:
		return nil
	case o.Room.ID != b.hide:
		return b.walk(o, b.hide, false)
	case has(o, match.Take, ""):
		return &match.Action{Kind: match.Take}
	case !b.searched:
		b.searched = true
		return &match.Action{Kind: match.Search}
	}
	b.gone = true // searched, and nothing to take: someone has it
	return b.hunt(o)
}

// notice remembers what the rival can see of you.
func (b *Practice) notice(o match.Observation) {
	for _, s := range o.Others {
		if s.Carrying {
			b.gone, b.last = true, o.Room.ID
		}
		if s.Watching != "" {
			b.watched[o.Room.ID] = s.Watching
		}
	}
}

// hunt goes to the dock and watches the entrance a carrier would use.
func (b *Practice) hunt(o match.Observation) *match.Action {
	if o.Room.ID != town.Dock {
		return b.walk(o, town.Dock, false)
	}
	way := b.town.Route(b.last, town.Dock, nil)
	if len(way) == 0 {
		return nil // the carrier is here already
	}
	via := way[len(way)-1].Passage
	if !has(o, match.Watch, via) {
		return nil
	}
	return &match.Action{Kind: match.Watch, Via: via}
}

// walk takes the first step of the quickest way to a room; careful keeps off
// entrances it saw watched, when there is another way.
func (b *Practice) walk(o match.Observation, to town.RoomID, careful bool) *match.Action {
	var skip func(town.RoomID, town.Exit) bool
	if careful {
		skip = func(_ town.RoomID, e town.Exit) bool { return b.watched[e.To] == e.Passage }
	}
	way := b.town.Route(o.Room.ID, to, skip)
	if way == nil {
		way = b.town.Route(o.Room.ID, to, nil)
	}
	if len(way) == 0 {
		return nil
	}
	return &match.Action{Kind: match.Move, Via: way[0].Passage}
}

func has(o match.Observation, k match.Kind, via string) bool {
	for _, op := range o.Options {
		if op.Action.Kind == k && op.Action.Via == via {
			return true
		}
	}
	return false
}

// Play runs a rival for player id: every poll it looks at the match and asks
// for its next action. It returns when the match is over, the host has
// stopped, or ctx is cancelled.
func Play(ctx context.Context, g Game, id match.PlayerID, b *Practice, poll time.Duration) {
	t := time.NewTicker(poll)
	defer t.Stop()
	cursor := 0
	for {
		o, err := g.Observe(ctx, id, cursor)
		if err != nil {
			return
		}
		cursor = o.Cursor
		if o.State == match.Over {
			return
		}
		if a := b.Next(o); a != nil {
			if _, err := g.Do(ctx, id, *a); err != nil {
				return
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}
