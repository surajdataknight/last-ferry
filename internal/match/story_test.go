package match

import (
	"slices"
	"testing"
	"time"

	"github.com/surajdataknight/last-ferry/internal/town"
)

func hidingRooms() []town.RoomID {
	var out []town.RoomID
	for _, h := range hideouts {
		out = append(out, h.Room)
	}
	return out
}

func TestStatementsOnlyNameHidingPlaces(t *testing.T) {
	for _, s := range Statements {
		for _, r := range s.Fits {
			if !slices.Contains(hidingRooms(), r) {
				t.Errorf("%q names %s, which is not a hiding place", s.Text, r)
			}
		}
	}
	if !slices.Equal(fourPlaces.Fits, hidingRooms()) {
		t.Errorf("the opening statement should list every hiding place")
	}
}

func TestTwoFactsPinDownEveryHidingPlace(t *testing.T) {
	for _, h := range hideouts {
		left := slices.Clone(fourPlaces.Fits)
		for _, f := range []fact{canal, keys} {
			s, _ := f.about(h)
			if !slices.Contains(s.Fits, h.Room) {
				t.Errorf("%s: %q is false", h.Room, s.Text)
			}
			left = slices.DeleteFunc(left, func(r town.RoomID) bool { return !slices.Contains(s.Fits, r) })
		}
		if !slices.Equal(left, []town.RoomID{h.Room}) {
			t.Errorf("%s: the two facts leave %v", h.Room, left)
		}
	}
}

func TestEveryFactHasTwoSources(t *testing.T) {
	sources := map[string]int{}
	count := func(c clue) {
		for _, h := range hideouts {
			line, s := c.tell(h)
			if line == "" || !slices.Contains(s.Fits, h.Room) {
				t.Errorf("a source of %q lies about %s", c.fact.yes.Text, h.Room)
			}
		}
		sources[c.fact.yes.Text]++
	}
	for _, n := range newPeople() {
		count(n.knows)
	}
	count(dockNote)
	for _, f := range []fact{canal, keys} {
		if sources[f.yes.Text] < 2 {
			t.Errorf("%q has %d sources, want 2", f.yes.Text, sources[f.yes.Text])
		}
	}
}

func TestRoutinesFollowRealPassages(t *testing.T) {
	port := town.Port()
	for _, cfg := range []Config{Standard(1), Quick(1), {Length: 4 * time.Minute}} {
		bells := cfg.Bells()
		for _, n := range newPeople() {
			at, last := n.at, time.Duration(0)
			for _, s := range n.route {
				when := bells[s.bell-1] + s.after
				if when <= last || when >= cfg.Length {
					t.Errorf("%v match: %s walks the %s at %v, out of order or after departure", cfg.Length, n.id, s.via, when)
				}
				last = when
				moved := false
				for _, e := range port.Exits(at) {
					if e.Passage == s.via {
						at, moved = e.To, true
						break
					}
				}
				if !moved {
					t.Errorf("%s: no %s out of %s", n.id, s.via, at)
				}
			}
		}
	}
}

func TestSeedsReachEveryHidingPlace(t *testing.T) {
	for _, r := range hidingRooms() {
		t.Logf("%-9s first seed %d", r, seedFor(t, r))
	}
}

// TestEveryHidingPlaceIsSolvable plays each hiding place in a quick match,
// twice: once from the porter and the dock note, once without the porter.
// It knows only what the journal says.
func TestEveryHidingPlaceIsSolvable(t *testing.T) {
	type lead struct {
		room town.RoomID
		act  Action
	}
	plans := map[string][]lead{
		"porter and dock note": {
			{town.Market, Action{Kind: Talk, Person: "porter"}},
			{town.Dock, Action{Kind: Search}},
		},
		"lamplighter and clerk": {
			{town.Bridge, Action{Kind: Talk, Person: "lamplighter"}},
			{town.Customs, Action{Kind: Talk, Person: "clerk"}},
		},
	}
	for _, room := range hidingRooms() {
		for name, plan := range plans {
			g := newGame(t, Quick(seedFor(t, room)))
			g.do(Action{Kind: Ready})
			for _, l := range plan {
				g.goTo(l.room)
				g.finish(l.act)
			}
			left := hidingRooms()
			for _, e := range g.look().Journal {
				i := slices.IndexFunc(Statements, func(s Statement) bool { return s.Text == e.Text })
				if i < 0 {
					t.Fatalf("%s, %s: journal line %q is not a known statement", room, name, e.Text)
				}
				left = slices.DeleteFunc(left, func(r town.RoomID) bool { return !slices.Contains(Statements[i].Fits, r) })
			}
			if len(left) != 1 {
				t.Fatalf("%s, %s: the journal leaves %v", room, name, left)
			}
			g.goTo(left[0])
			g.finish(Action{Kind: Search})
			g.finish(Action{Kind: Take})
			g.goTo(town.Dock)
			g.finish(Action{Kind: Board})
			spare := g.look().Departs - g.look().Clock
			g.wait(spare)
			o := g.look()
			if o.Outcome == nil || !o.Outcome.Won {
				t.Fatalf("%s, %s: want a win, got %+v", room, name, o.Outcome)
			}
			t.Logf("%-9s %-22s aboard with %v to spare", room, name, spare)
		}
	}
}
