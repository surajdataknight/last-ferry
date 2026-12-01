package match

import (
	"slices"
	"testing"
	"time"

	"github.com/surajdataknight/last-ferry/internal/town"
)

// mapOf lists a map's rooms as "id" for rooms stood in and "id?" for rooms
// only seen, and its passages by name.
func mapOf(o Observation) (rooms, passages []string) {
	for _, r := range o.Map.Rooms {
		if r.Been {
			rooms = append(rooms, string(r.ID))
		} else {
			rooms = append(rooms, string(r.ID)+"?")
		}
	}
	for _, p := range o.Map.Passages {
		passages = append(passages, p.Name)
	}
	return rooms, passages
}

func TestMapStartsWithTheMarketAndWhereItsExitsLead(t *testing.T) {
	g := newGame(t, Standard(1))
	o := g.look()
	rooms, passages := mapOf(o)
	if want := []string{"market", "inn?", "ropewalk?", "dock?"}; !slices.Equal(rooms, want) {
		t.Errorf("rooms %v, want %v", rooms, want)
	}
	if want := []string{"inn door", "net alley", "market stairs"}; !slices.Equal(passages, want) {
		t.Errorf("passages %v, want %v", passages, want)
	}
	if o.Map.Width != 6 || o.Map.Height != 4 {
		t.Errorf("map size %d x %d, want the whole town's 6 x 4", o.Map.Width, o.Map.Height)
	}
	for _, r := range o.Map.Rooms {
		want, _ := town.Port().Room(r.ID)
		if r.Name != want.Name || r.X != want.X || r.Y != want.Y {
			t.Errorf("%s drawn as %q at %d,%d", r.ID, r.Name, r.X, r.Y)
		}
	}
}

func TestMapGrowsOnArrivalAndKeepsWhatYouFound(t *testing.T) {
	g := newGame(t, Standard(1))
	g.do(Action{Kind: Ready})
	g.do(Action{Kind: Move, Via: "market stairs"})
	g.wait(19 * time.Second)
	if rooms, _ := mapOf(g.look()); slices.Contains(rooms, "dock") || slices.Contains(rooms, "customs?") {
		t.Fatalf("mid-walk the map already shows the dock's side: %v", rooms)
	}
	g.wait(time.Second)
	rooms, passages := mapOf(g.look())
	if want := []string{"market", "inn?", "ropewalk?", "customs?", "dock"}; !slices.Equal(rooms, want) {
		t.Errorf("at the dock: rooms %v, want %v", rooms, want)
	}
	if want := []string{"inn door", "net alley", "market stairs", "customs gate"}; !slices.Equal(passages, want) {
		t.Errorf("at the dock: passages %v, want %v", passages, want)
	}
	g.finish(Action{Kind: Move, Via: "market stairs"})
	if again, _ := mapOf(g.look()); !slices.Equal(again, rooms) {
		t.Errorf("back in the market the map changed: %v, was %v", again, rooms)
	}
}

func TestMapIsEachPlayersOwn(t *testing.T) {
	g := newDuel(t, Standard(1))
	g.doAs(Rival, Action{Kind: Move, Via: "net alley"})
	g.wait(30 * time.Second)
	g.doAs(Rival, Action{Kind: Move, Via: "towpath"})
	g.wait(40 * time.Second)
	if o := g.lookAs(Rival); o.Room.ID != town.Bridge {
		t.Fatalf("the rival should be on the bridge, is in %s", o.Room.ID)
	}
	rival, _ := mapOf(g.lookAs(Rival))
	if !slices.Contains(rival, "bridge") || !slices.Contains(rival, "warehouse?") {
		t.Errorf("the rival's map lacks the bridge it stands on: %v", rival)
	}
	mine, passages := mapOf(g.look())
	if want := []string{"market", "inn?", "ropewalk?", "dock?"}; !slices.Equal(mine, want) {
		t.Errorf("your map shows the rival's walk: %v", mine)
	}
	if slices.Contains(passages, "towpath") {
		t.Errorf("your map shows the towpath you never saw: %v", passages)
	}
}

func TestObservedMapIsACopy(t *testing.T) {
	g := newGame(t, Standard(1))
	o := g.look()
	o.Map.Rooms[0].Name = "changed"
	o.Map.Passages[0].Name = "changed"
	if again := g.look(); again.Map.Rooms[0].Name == "changed" || again.Map.Passages[0].Name == "changed" {
		t.Fatal("changing an observation's map changed the match")
	}
}

func TestDoingSaysWhenItStarted(t *testing.T) {
	g := newDuel(t, Standard(1))
	g.wait(7 * time.Second)
	g.do(Action{Kind: Search})
	if d := g.look().Doing; d == nil || d.Since != 7*time.Second || d.Ends != 37*time.Second {
		t.Fatalf("a search from 0:07: %+v", d)
	}
	g.do(Action{Kind: Stop})
	g.do(Action{Kind: Watch, Via: "inn door"})
	if d := g.look().Doing; d == nil || d.Since != 7*time.Second || d.Ends != 17*time.Second || d.Set {
		t.Fatalf("getting ready to watch from 0:07: %+v", d)
	}
	g.wait(10 * time.Second)
	if d := g.look().Doing; d == nil || d.Since != 17*time.Second || d.Ends != 77*time.Second || !d.Set {
		t.Fatalf("a watch set at 0:17: %+v", d)
	}
}
