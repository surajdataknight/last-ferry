package town

import (
	"errors"
	"slices"
	"testing"
	"time"
)

func TestPortIsConsistent(t *testing.T) {
	if _, err := New(portRooms, portPassages); err != nil {
		t.Fatal(err)
	}
	if n := len(Port().Rooms()); n != 7 {
		t.Fatalf("want 7 rooms, got %d", n)
	}
}

func TestNewRejectsBrokenMaps(t *testing.T) {
	rooms := []Room{{ID: "a"}, {ID: "b", X: 2}, {ID: "c", X: 4}}
	cases := map[string][]Passage{
		"unknown room":     {{Name: "p", A: "a", FromA: North, B: "zz", FromB: South, Walk: time.Second}},
		"direction reused": {{Name: "p", A: "a", FromA: North, B: "b", FromB: South, Walk: time.Second}, {Name: "q", A: "a", FromA: North, B: "c", FromB: South, Walk: time.Second}},
		"name reused":      {{Name: "p", A: "a", FromA: North, B: "b", FromB: South, Walk: time.Second}, {Name: "p", A: "a", FromA: East, B: "c", FromB: West, Walk: time.Second}},
		"unreachable room": {{Name: "p", A: "a", FromA: North, B: "b", FromB: South, Walk: time.Second}},
		"no walk time":     {{Name: "p", A: "a", FromA: North, B: "b", FromB: South}, {Name: "q", A: "a", FromA: East, B: "c", FromB: West, Walk: time.Second}},
	}
	for name, passages := range cases {
		if _, err := New(rooms, passages); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
	ok := []Passage{{Name: "p", A: "a", FromA: East, B: "b", FromB: West, Walk: time.Second}}
	if _, err := New(rooms[:2], ok); err != nil {
		t.Fatalf("a good two-room map: %v", err)
	}
	if _, err := New([]Room{{ID: "a"}, {ID: "b"}}, ok); err == nil {
		t.Error("two rooms in the same spot: want an error")
	}
}

// TestDrawingMatchesDirections checks the drawn map against the compass: a
// passage that leaves a room northward leads to a room drawn further north.
func TestDrawingMatchesDirections(t *testing.T) {
	town := Port()
	ahead := func(from, to Room, d Dir) bool {
		switch d {
		case North:
			return to.Y < from.Y
		case South:
			return to.Y > from.Y
		case East:
			return to.X > from.X
		}
		return to.X < from.X
	}
	for _, p := range town.Passages() {
		a, _ := town.Room(p.A)
		b, _ := town.Room(p.B)
		if !ahead(a, b, p.FromA) || !ahead(b, a, p.FromB) {
			t.Errorf("%q: %s at %d,%d and %s at %d,%d disagree with %s / %s",
				p.Name, a.ID, a.X, a.Y, b.ID, b.X, b.Y, p.FromA, p.FromB)
		}
	}
	if w, h := town.Size(); w != 6 || h != 4 {
		t.Errorf("map size %d x %d, want 6 x 4", w, h)
	}
}

func TestEveryPassageWorksBothWays(t *testing.T) {
	town := Port()
	for _, room := range town.Rooms() {
		for _, out := range town.Exits(room.ID) {
			back := false
			for _, in := range town.Exits(out.To) {
				if in.To == room.ID && in.Passage == out.Passage {
					back = true
				}
			}
			if !back {
				t.Errorf("%s -> %s by %q has no way back", room.ID, out.To, out.Passage)
			}
		}
	}
}

func TestDockHasTwoNamedEntrances(t *testing.T) {
	town := Port()
	got := town.Entrances(Dock)
	slices.Sort(got)
	want := []string{"customs gate", "market stairs"}
	if !slices.Equal(got, want) {
		t.Fatalf("dock entrances: got %v, want %v", got, want)
	}
	from := map[RoomID]bool{}
	for _, e := range town.Exits(Dock) {
		from[e.To] = true
	}
	if len(from) != 2 {
		t.Fatalf("the two entrances should come from two different rooms, got %v", from)
	}
}

// walk follows a list of directions and returns where it ends, the entrance it
// arrived by, and the total walk time.
func walk(t *testing.T, town *Town, from RoomID, dirs ...Dir) (RoomID, string, time.Duration) {
	t.Helper()
	at, entrance, total := from, "", time.Duration(0)
	for _, d := range dirs {
		e, err := town.Move(at, d)
		if err != nil {
			t.Fatalf("from %s going %s: %v", at, d, err)
		}
		at, entrance, total = e.To, e.Passage, total+e.Walk
	}
	return at, entrance, total
}

func TestTwoRoutesFromRopewalkToDock(t *testing.T) {
	town := Port()
	shortEnd, shortGate, shortTime := walk(t, town, Ropewalk, South, South)
	longEnd, longGate, longTime := walk(t, town, Ropewalk, East, South, South)
	if shortEnd != Dock || longEnd != Dock {
		t.Fatalf("both routes should end at the dock, got %s and %s", shortEnd, longEnd)
	}
	if shortGate != "market stairs" || longGate != "customs gate" {
		t.Fatalf("routes should arrive by different entrances, got %q and %q", shortGate, longGate)
	}
	if shortTime >= longTime {
		t.Fatalf("cutting through the market (%v) should beat the long way (%v)", shortTime, longTime)
	}
}

func TestDockStaysReachableWhenAnyLoopPassageIsBlocked(t *testing.T) {
	loop := []string{"net alley", "market stairs", "towpath", "bridge road", "customs gate"}
	for _, blocked := range loop {
		var kept []Passage
		for _, p := range portPassages {
			if p.Name != blocked {
				kept = append(kept, p)
			}
		}
		if _, err := New(portRooms, kept); err != nil {
			t.Errorf("without %q: %v", blocked, err)
		}
	}
}

func TestInvalidMoveReturnsErrNoWay(t *testing.T) {
	town := Port()
	for _, room := range town.Rooms() {
		open := map[Dir]bool{}
		for _, e := range town.Exits(room.ID) {
			open[e.Dir] = true
		}
		for _, d := range Dirs {
			if open[d] {
				continue
			}
			if _, err := town.Move(room.ID, d); !errors.Is(err, ErrNoWay) {
				t.Errorf("%s %s: want ErrNoWay, got %v", room.ID, d, err)
			}
		}
	}
	if _, err := town.Move("nowhere", North); err == nil {
		t.Error("unknown room: want an error")
	}
}
