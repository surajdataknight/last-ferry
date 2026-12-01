// Package town holds the hand-authored port town: its rooms and the named
// passages between them.
package town

import (
	"errors"
	"fmt"
	"sort"
	"time"
)

// RoomID names a room in code and in tests.
type RoomID string

// Dir is a compass direction a player can walk in.
type Dir string

const (
	North Dir = "north"
	East  Dir = "east"
	South Dir = "south"
	West  Dir = "west"
)

// Dirs lists the directions in display order.
var Dirs = []Dir{North, East, South, West}

// Room is one place in town.
type Room struct {
	ID          RoomID
	Name        string
	Description string
	// X and Y place the room on a drawn map, X to the east and Y to the
	// south. Neighbouring rooms are 2 apart, so a room can sit halfway.
	X, Y int
}

// Passage joins two rooms. Its name is the same from both sides and is the
// entrance name a player sees when arriving through it.
type Passage struct {
	Name string
	A, B RoomID
	// FromA is the direction you walk from A to reach B; FromB the reverse.
	FromA, FromB Dir
	Walk         time.Duration
}

// Exit is a passage seen from one room.
type Exit struct {
	Dir     Dir
	Passage string
	To      RoomID
	Walk    time.Duration
}

// Town is the whole map. It is read-only after construction.
type Town struct {
	rooms    map[RoomID]Room
	order    []RoomID
	passages []Passage
}

// ErrNoWay is returned for a move in a direction that has no exit.
var ErrNoWay = errors.New("no way that direction")

// New builds a town and checks it.
func New(rooms []Room, passages []Passage) (*Town, error) {
	t := &Town{rooms: map[RoomID]Room{}, passages: passages}
	for _, r := range rooms {
		if _, dup := t.rooms[r.ID]; dup {
			return nil, fmt.Errorf("room %q defined twice", r.ID)
		}
		t.rooms[r.ID] = r
		t.order = append(t.order, r.ID)
	}
	if err := t.validate(); err != nil {
		return nil, err
	}
	return t, nil
}

func (t *Town) validate() error {
	names := map[string]bool{}
	used := map[RoomID]map[Dir]string{}
	claim := func(room RoomID, d Dir, passage string) error {
		if _, ok := t.rooms[room]; !ok {
			return fmt.Errorf("passage %q: unknown room %q", passage, room)
		}
		if !validDir(d) {
			return fmt.Errorf("passage %q: bad direction %q", passage, d)
		}
		if used[room] == nil {
			used[room] = map[Dir]string{}
		}
		if other, taken := used[room][d]; taken {
			return fmt.Errorf("room %q: %s used by both %q and %q", room, d, other, passage)
		}
		used[room][d] = passage
		return nil
	}
	for _, p := range t.passages {
		if p.Name == "" || names[p.Name] {
			return fmt.Errorf("passage name %q is empty or used twice", p.Name)
		}
		names[p.Name] = true
		if p.A == p.B {
			return fmt.Errorf("passage %q loops back to %q", p.Name, p.A)
		}
		if p.Walk <= 0 {
			return fmt.Errorf("passage %q has no walk time", p.Name)
		}
		if err := claim(p.A, p.FromA, p.Name); err != nil {
			return err
		}
		if err := claim(p.B, p.FromB, p.Name); err != nil {
			return err
		}
	}
	if len(t.order) == 0 {
		return errors.New("town has no rooms")
	}
	spots := map[[2]int]RoomID{}
	for _, id := range t.order {
		r := t.rooms[id]
		if r.X < 0 || r.Y < 0 {
			return fmt.Errorf("room %q is off the map at %d,%d", id, r.X, r.Y)
		}
		if other, taken := spots[[2]int{r.X, r.Y}]; taken {
			return fmt.Errorf("rooms %q and %q are drawn in the same spot", other, id)
		}
		spots[[2]int{r.X, r.Y}] = id
	}
	seen := map[RoomID]bool{t.order[0]: true}
	queue := []RoomID{t.order[0]}
	for len(queue) > 0 {
		at := queue[0]
		queue = queue[1:]
		for _, e := range t.Exits(at) {
			if !seen[e.To] {
				seen[e.To] = true
				queue = append(queue, e.To)
			}
		}
	}
	for _, id := range t.order {
		if !seen[id] {
			return fmt.Errorf("room %q cannot be reached", id)
		}
	}
	return nil
}

func validDir(d Dir) bool {
	for _, x := range Dirs {
		if x == d {
			return true
		}
	}
	return false
}

// Room returns the room with the given id.
func (t *Town) Room(id RoomID) (Room, bool) {
	r, ok := t.rooms[id]
	return r, ok
}

// Rooms returns every room in authored order.
func (t *Town) Rooms() []Room {
	out := make([]Room, 0, len(t.order))
	for _, id := range t.order {
		out = append(out, t.rooms[id])
	}
	return out
}

// Size is how far the drawn map reaches: the largest X and Y of any room.
func (t *Town) Size() (w, h int) {
	for _, r := range t.rooms {
		w, h = max(w, r.X), max(h, r.Y)
	}
	return w, h
}

// Passages returns every passage in authored order.
func (t *Town) Passages() []Passage {
	return append([]Passage(nil), t.passages...)
}

// Exits lists the ways out of a room in compass order.
func (t *Town) Exits(from RoomID) []Exit {
	var out []Exit
	for _, p := range t.passages {
		switch from {
		case p.A:
			out = append(out, Exit{Dir: p.FromA, Passage: p.Name, To: p.B, Walk: p.Walk})
		case p.B:
			out = append(out, Exit{Dir: p.FromB, Passage: p.Name, To: p.A, Walk: p.Walk})
		}
	}
	sort.Slice(out, func(i, j int) bool { return dirRank(out[i].Dir) < dirRank(out[j].Dir) })
	return out
}

// Entrances lists the passage names that lead into a room.
func (t *Town) Entrances(room RoomID) []string {
	var out []string
	for _, e := range t.Exits(room) {
		out = append(out, e.Passage)
	}
	return out
}

func dirRank(d Dir) int {
	for i, x := range Dirs {
		if x == d {
			return i
		}
	}
	return len(Dirs)
}

// Move walks from a room in a direction. On error the caller stays where it
// was: Move never returns a partial result.
func (t *Town) Move(from RoomID, d Dir) (Exit, error) {
	if _, ok := t.rooms[from]; !ok {
		return Exit{}, fmt.Errorf("unknown room %q", from)
	}
	for _, e := range t.Exits(from) {
		if e.Dir == d {
			return e, nil
		}
	}
	return Exit{}, ErrNoWay
}

// Route is the quickest walk between two rooms, as the exits to take in
// order. A non-nil skip leaves out any step it returns true for, so a walker
// can keep away from one entrance; the result is nil when no walk is left.
func (t *Town) Route(from, to RoomID, skip func(from RoomID, e Exit) bool) []Exit {
	if from == to {
		return []Exit{}
	}
	type hop struct {
		from RoomID
		exit Exit
	}
	dist := map[RoomID]time.Duration{from: 0}
	back := map[RoomID]hop{}
	done := map[RoomID]bool{}
	for {
		var at RoomID
		best := time.Duration(-1)
		for _, id := range t.order {
			if d, ok := dist[id]; ok && !done[id] && (best < 0 || d < best) {
				at, best = id, d
			}
		}
		if best < 0 {
			break
		}
		done[at] = true
		for _, e := range t.Exits(at) {
			if skip != nil && skip(at, e) {
				continue
			}
			if d, ok := dist[e.To]; !ok || best+e.Walk < d {
				dist[e.To] = best + e.Walk
				back[e.To] = hop{at, e}
			}
		}
	}
	if _, ok := dist[to]; !ok {
		return nil
	}
	var path []Exit
	for r := to; r != from; r = back[r].from {
		path = append([]Exit{back[r].exit}, path...)
	}
	return path
}
