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
	for _, e := range g.m.town.Route(g.look().Room.ID, room, nil) {
		g.finish(Action{Kind: Move, Via: e.Passage})
	}
	if at := g.look().Room.ID; at != room {
		g.t.Fatalf("goTo %s: ended in %s", room, at)
	}
}

// newDuel is a match between you and the rival, both ready, the clock
// running.
func newDuel(t *testing.T, cfg Config) *game {
	t.Helper()
	c := NewFakeClock()
	m, err := New(cfg, c, You, Rival)
	if err != nil {
		t.Fatal(err)
	}
	g := &game{t: t, m: m, clock: c}
	g.doAs(Rival, Action{Kind: Ready})
	g.do(Action{Kind: Ready})
	return g
}

func (g *game) lookAs(id PlayerID) Observation {
	g.t.Helper()
	o, err := g.m.Observe(id, 0)
	if err != nil {
		g.t.Fatal(err)
	}
	return o
}

func (g *game) doAs(id PlayerID, a Action) {
	g.t.Helper()
	if r := g.m.Do(id, a); !r.OK {
		g.t.Fatalf("%s: %+v refused: %s", id, a, r.Reason)
	}
}

// heardAs counts a player's events that contain text.
func (g *game) heardAs(id PlayerID, text string) int {
	n := 0
	for _, e := range g.lookAs(id).Events {
		if strings.Contains(e.Text, text) {
			n++
		}
	}
	return n
}

// put walks a player to a room without the clock: a test set-up shortcut.
func (g *game) put(id PlayerID, room town.RoomID) {
	g.m.players[id].at = room
}

// give hands a player the relic without the clock: a test set-up shortcut.
func (g *game) give(id PlayerID) {
	g.m.relicBy = id
	g.m.players[id].carrying = true
	g.m.trail = append(g.m.trail, handoff{at: g.m.now, to: id})
}

// carriers counts the players who carry the relic.
func (g *game) carriers() int {
	g.m.catchUp()
	n := 0
	for _, p := range g.m.players {
		if p.carrying {
			n++
		}
	}
	return n
}
