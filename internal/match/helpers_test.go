package match

import (
	"strings"
	"testing"
	"time"

	"github.com/surajdataknight/last-ferry/internal/town"
)

// game drives a match with a fake clock.
type game struct {
	t     *testing.T
	m     *Match
	clock *FakeClock
}

func newGame(t *testing.T, cfg Config) *game {
	t.Helper()
	c := NewFakeClock()
	m, err := New(cfg, c)
	if err != nil {
		t.Fatal(err)
	}
	return &game{t: t, m: m, clock: c}
}

// seedFor finds a seed that hides the relic in room.
func seedFor(t *testing.T, room town.RoomID) int64 {
	t.Helper()
	for s := int64(1); s < 1000; s++ {
		if pickHideout(s).Room == room {
			return s
		}
	}
	t.Fatalf("no seed hides the relic in %s", room)
	return 0
}

func (g *game) look() Observation {
	g.t.Helper()
	o, err := g.m.Observe(You, 0)
	if err != nil {
		g.t.Fatal(err)
	}
	return o
}

func (g *game) do(a Action) {
	g.t.Helper()
	if r := g.m.Do(You, a); !r.OK {
		g.t.Fatalf("%+v refused: %s", a, r.Reason)
	}
}

// finish asks for an action and moves the clock to the moment it is done.
func (g *game) finish(a Action) {
	g.t.Helper()
	g.do(a)
	o := g.look()
	if o.Doing == nil {
		g.t.Fatalf("%+v: nothing in progress", a)
	}
	g.clock.Advance(o.Doing.Ends - o.Clock)
}

func (g *game) wait(d time.Duration) { g.clock.Advance(d) }

// waitUntil moves the clock to a match time.
func (g *game) waitUntil(at time.Duration) {
	g.t.Helper()
	now := g.look().Clock
	if at < now {
		g.t.Fatalf("waitUntil %v: already %v", at, now)
	}
	g.clock.Advance(at - now)
}

// heard counts the player's events that contain text.
func (g *game) heard(text string) int {
	n := 0
	for _, e := range g.look().Events {
		if strings.Contains(e.Text, text) {
			n++
		}
	}
	return n
}

// goTo walks the quickest way to a room.
func (g *game) goTo(room town.RoomID) {
	g.t.Helper()
	for _, via := range route(g.m.town, g.look().Room.ID, room) {
		g.finish(Action{Kind: Move, Via: via})
	}
	if at := g.look().Room.ID; at != room {
		g.t.Fatalf("goTo %s: ended in %s", room, at)
	}
}

// route lists the passages of the quickest walk between two rooms.
func route(t *town.Town, from, to town.RoomID) []string {
	type hop struct {
		from    town.RoomID
		passage string
	}
	dist := map[town.RoomID]time.Duration{from: 0}
	back := map[town.RoomID]hop{}
	done := map[town.RoomID]bool{}
	for {
		var at town.RoomID
		best := time.Duration(-1)
		for _, r := range t.Rooms() {
			if d, ok := dist[r.ID]; ok && !done[r.ID] && (best < 0 || d < best) {
				at, best = r.ID, d
			}
		}
		if best < 0 {
			break
		}
		done[at] = true
		for _, e := range t.Exits(at) {
			if d, ok := dist[e.To]; !ok || best+e.Walk < d {
				dist[e.To] = best + e.Walk
				back[e.To] = hop{at, e.Passage}
			}
		}
	}
	var path []string
	for r := to; r != from; r = back[r].from {
		path = append([]string{back[r].passage}, path...)
	}
	return path
}
