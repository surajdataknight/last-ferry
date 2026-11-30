package match

import (
	"strings"
	"testing"
	"time"

	"github.com/surajdataknight/last-ferry/internal/town"
)

const sec = time.Second

func watchVia(via string) Action { return Action{Kind: Watch, Via: via} }
func walkVia(via string) Action  { return Action{Kind: Move, Via: via} }

func TestWatchCatchesTheCarrierAtThatEntrance(t *testing.T) {
	g := newDuel(t, Standard(1))
	g.put(You, town.Dock)
	g.put(Rival, town.Market)
	g.give(Rival)
	g.do(watchVia("market stairs"))
	g.wait(5 * sec)
	g.doAs(Rival, walkVia("market stairs"))
	g.wait(20 * sec)

	you, rival := g.look(), g.lookAs(Rival)
	if !you.Carrying || rival.Carrying || g.carriers() != 1 || g.m.relicBy != You {
		t.Fatalf("after the catch: you carry %v, rival carries %v, %d carriers", you.Carrying, rival.Carrying, g.carriers())
	}
	if g.heard("into your watch. It is yours now") != 1 || g.heardAs(Rival, "takes the relic from you as you come in") != 1 {
		t.Fatal("both players should be told about the catch once")
	}
	if you.Doing != nil {
		t.Fatalf("the watch should end with the catch, still %+v", you.Doing)
	}
	if rival.Room.ID != town.Dock || rival.ArrivedBy != "market stairs" {
		t.Fatalf("the caught rival should still arrive: %s by %q", rival.Room.ID, rival.ArrivedBy)
	}
	g.wait(time.Minute)
	if g.carriers() != 1 || g.heard("into your watch. It is yours now") != 1 {
		t.Fatal("a catch must happen once")
	}
}

func TestTheOtherEntranceSlipsPastTheWatch(t *testing.T) {
	g := newDuel(t, Standard(1))
	g.put(You, town.Dock)
	g.put(Rival, town.Customs)
	g.give(Rival)
	g.do(watchVia("market stairs"))
	g.wait(5 * sec)
	g.doAs(Rival, walkVia("customs gate"))
	g.wait(20 * sec)

	if !g.lookAs(Rival).Carrying || g.look().Carrying {
		t.Fatal("the rival came by the other entrance and should keep the relic")
	}
	if d := g.look().Doing; d == nil || d.Kind != Watch || !d.Set {
		t.Fatalf("your watch should go on: %+v", d)
	}
	if g.heard("with a bundle. You are watching the market stairs") != 1 {
		t.Fatal("the watcher should learn the carrier came the other way")
	}
	if g.heardAs(Rival, "not on the customs gate: you slip past with the relic") != 1 {
		t.Fatal("the carrier should learn they got past a watch")
	}
}

// Both ends of a watch count: an arrival at the moment it is set, and one at
// the moment it ends, are caught.
func TestWatchTimingBothEndsCount(t *testing.T) {
	cases := []struct {
		name            string
		room            town.RoomID // where you watch
		from            town.RoomID // where the carrier comes from
		via             string
		watchAt, walkAt time.Duration
		caught          bool
		told            string // what you hear
	}{
		{"arrives as the watch is set, walk asked first", town.Dock, town.Market, "market stairs", 10 * sec, 0, true, "into your watch. It is yours now"},
		{"arrives as the watch is set, watch asked first", town.Inn, town.Market, "inn door", 0, 0, true, "into your watch. It is yours now"},
		{"arrives a second before it is set", town.Dock, town.Market, "market stairs", 11 * sec, 0, false, "before your watch is set"},
		{"arrives as the watch ends", town.Dock, town.Market, "market stairs", 0, 50 * sec, true, "into your watch. It is yours now"},
		{"arrives a second after it ends", town.Dock, town.Market, "market stairs", 0, 51 * sec, false, "Your watch on the market stairs ends"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := newDuel(t, Standard(1))
			g.put(You, c.room)
			g.put(Rival, c.from)
			g.give(Rival)
			steps := []struct {
				at time.Duration
				fn func()
			}{{c.watchAt, func() { g.do(watchVia(c.via)) }}, {c.walkAt, func() { g.doAs(Rival, walkVia(c.via)) }}}
			if c.walkAt < c.watchAt {
				steps[0], steps[1] = steps[1], steps[0]
			}
			for _, s := range steps {
				g.waitUntil(s.at)
				s.fn()
			}
			g.wait(2 * time.Minute)
			if got := g.look().Carrying; got != c.caught {
				t.Fatalf("caught = %v, want %v", got, c.caught)
			}
			if g.carriers() != 1 {
				t.Fatalf("%d carriers", g.carriers())
			}
			if g.heard(c.told) != 1 {
				t.Fatalf("you should hear %q once", c.told)
			}
		})
	}
}

func TestWatchLetsAnEmptyHandedWalkerThrough(t *testing.T) {
	g := newDuel(t, Standard(1))
	g.put(You, town.Dock)
	g.do(watchVia("market stairs"))
	g.wait(5 * sec)
	g.doAs(Rival, walkVia("market stairs"))
	g.wait(20 * sec)
	if g.carriers() != 0 || g.m.relicBy != "" {
		t.Fatal("nobody carries the relic, so nothing can change hands")
	}
	if d := g.look().Doing; d == nil || !d.Set {
		t.Fatalf("the watch should go on: %+v", d)
	}
	if g.heard("empty-handed. You keep watching") != 1 {
		t.Fatal("the watcher should be told who came in")
	}
}

func TestWatchIsShownBeforeYouCommit(t *testing.T) {
	g := newDuel(t, Standard(1))
	g.put(You, town.Dock)
	g.wait(30 * sec)
	var watches []Option
	for _, op := range g.look().Options {
		if op.Action.Kind == Watch {
			watches = append(watches, op)
		}
	}
	if len(watches) != 2 {
		t.Fatalf("the dock has two entrances to watch, got %+v", watches)
	}
	for _, op := range watches {
		if op.Takes != 10*sec || op.Until != 100*sec || !strings.Contains(op.Label, op.Action.Via) {
			t.Fatalf("watch option should show the entrance, 10s to prepare and the end at 1:40: %+v", op)
		}
	}

	solo := newGame(t, Standard(1))
	solo.do(Action{Kind: Ready})
	for _, op := range solo.look().Options {
		if op.Action.Kind == Watch {
			t.Fatal("a solo match has nobody to watch for")
		}
	}
}

func TestWatchRefusals(t *testing.T) {
	g := newDuel(t, Standard(1))
	for _, c := range []struct {
		a    Action
		want string
	}{
		{watchVia("customs gate"), "no customs gate into the Fish Market"},
		{Action{Kind: Watch}, "which entrance"},
	} {
		if r := g.m.Do(You, c.a); r.OK || !strings.Contains(r.Reason, c.want) {
			t.Fatalf("%+v: %+v, want %q", c.a, r, c.want)
		}
	}
	g.do(watchVia("net alley"))
	if r := g.m.Do(You, watchVia("inn door")); r.OK || !strings.Contains(r.Reason, "busy getting ready to watch") {
		t.Fatalf("a second watch: %+v", r)
	}
	g.do(Action{Kind: Stop})
	g.give(You)
	if r := g.m.Do(You, watchVia("net alley")); r.OK || !strings.Contains(r.Reason, "carry the relic yourself") {
		t.Fatalf("watch while carrying: %+v", r)
	}
	late := newDuel(t, Standard(1))
	late.waitUntil(15*time.Minute - 5*sec)
	if r := late.m.Do(You, watchVia("net alley")); r.OK || !strings.Contains(r.Reason, "Too late") {
		t.Fatalf("watch that cannot be set before she sails: %+v", r)
	}
}

func TestStopEndsAWatch(t *testing.T) {
	g := newDuel(t, Standard(1))
	g.put(You, town.Dock)
	g.put(Rival, town.Market)
	g.give(Rival)
	g.do(watchVia("market stairs"))
	g.wait(15 * sec)
	g.do(Action{Kind: Stop})
	g.doAs(Rival, walkVia("market stairs"))
	g.wait(20 * sec)
	if !g.lookAs(Rival).Carrying {
		t.Fatal("a stopped watch must not catch anyone")
	}
}

func TestSimultaneousTakesGiveOneRelic(t *testing.T) {
	g := newDuel(t, Standard(seedFor(t, town.Ropewalk)))
	g.put(You, town.Ropewalk)
	g.put(Rival, town.Ropewalk)
	g.do(Action{Kind: Search})
	g.doAs(Rival, Action{Kind: Search})
	g.wait(30 * sec)
	g.do(Action{Kind: Take})
	g.doAs(Rival, Action{Kind: Take})
	if r := g.m.Do(Rival, Action{Kind: Take}); r.OK {
		t.Fatal("a repeated take must be refused while the first is in progress")
	}
	g.wait(5 * sec)
	if g.carriers() != 1 || !g.look().Carrying {
		t.Fatalf("the first to ask should get the one relic; %d carriers", g.carriers())
	}
	if g.heardAs(Rival, "gone before you can take it") != 1 {
		t.Fatal("the second taker should be told it is gone")
	}
	if g.heardAs(Rival, "Your rival lifts a wrapped bundle out of a hiding place") != 1 {
		t.Fatal("the rival should see you take it")
	}
	if r := g.m.Do(Rival, Action{Kind: Take}); r.OK {
		t.Fatal("nothing is left to take")
	}
}

// After a catch both players stand in the same room. The one who lost the
// relic cannot set a watch ahead of a carrier who moves on at once, but can
// win it back from one who dawdles.
func TestNoInstantStealBack(t *testing.T) {
	setup := func(t *testing.T) *game {
		g := newDuel(t, Standard(1))
		g.put(Rival, town.Ropewalk)
		g.give(Rival)
		g.do(watchVia("net alley"))
		g.wait(5 * sec)
		g.doAs(Rival, walkVia("net alley"))
		g.wait(30 * sec)
		if !g.look().Carrying {
			t.Fatal("set-up: you should catch the rival in the market")
		}
		return g
	}

	t.Run("the new carrier moves on at once", func(t *testing.T) {
		g := setup(t)
		g.doAs(Rival, walkVia("market stairs"))
		g.do(walkVia("market stairs"))
		g.wait(20 * sec)
		g.doAs(Rival, watchVia("market stairs"))
		g.do(Action{Kind: Board})
		g.wait(10 * sec)
		if !g.look().Aboard || !g.look().Carrying || g.carriers() != 1 {
			t.Fatal("you should be aboard with the relic")
		}
	})

	t.Run("the new carrier dawdles", func(t *testing.T) {
		g := setup(t)
		g.doAs(Rival, walkVia("market stairs"))
		g.wait(20 * sec)
		g.doAs(Rival, watchVia("market stairs"))
		g.wait(15 * sec)
		g.do(walkVia("market stairs"))
		g.wait(20 * sec)
		if g.look().Carrying || !g.lookAs(Rival).Carrying || g.carriers() != 1 {
			t.Fatal("the rival should win the relic back at the stairs")
		}
	})
}

func TestYouSeeYourRivalOnlyInTheSameRoom(t *testing.T) {
	g := newDuel(t, Standard(1))
	if o := g.look(); len(o.Others) != 1 || o.Others[0].Name != "your rival" || o.Others[0].Carrying {
		t.Fatalf("at the start the rival is in the market with you: %+v", o.Others)
	}
	g.doAs(Rival, walkVia("inn door"))
	if o := g.look(); len(o.Others) != 1 || o.Others[0].Doing != "setting off by the inn door" {
		t.Fatalf("while walking the rival is still here: %+v", o.Others)
	}
	if g.heard("Your rival sets off by the inn door.") != 1 {
		t.Fatal("you should see the rival set off")
	}
	g.wait(10 * sec)
	if o := g.look(); len(o.Others) != 0 {
		t.Fatalf("across town the rival is not visible: %+v", o.Others)
	}
	g.give(Rival)
	g.doAs(Rival, Action{Kind: Search})
	if o := g.look(); len(o.Others) != 0 || strings.Contains(eventText(o), "searching") {
		t.Fatal("what the rival does in another room must not reach you")
	}
	g.wait(30 * sec)
	g.doAs(Rival, walkVia("inn door"))
	g.wait(10 * sec)
	o := g.look()
	if len(o.Others) != 1 || !o.Others[0].Carrying {
		t.Fatalf("the rival is back with a bundle: %+v", o.Others)
	}
	if g.heard("Your rival comes in by the inn door, carrying a wrapped bundle.") != 1 {
		t.Fatal("you should see the rival come in with the bundle")
	}
}

func TestOnlyWhoSawItPreparedKnowsTheEntrance(t *testing.T) {
	g := newDuel(t, Standard(1))
	g.put(You, town.Dock)
	g.put(Rival, town.Dock)
	g.do(watchVia("customs gate"))
	if g.heardAs(Rival, "Your rival settles in to watch the customs gate.") != 1 {
		t.Fatal("a rival in the room sees the watch prepared")
	}
	g.wait(10 * sec)
	if d := g.lookAs(Rival).Others[0].Doing; d != "watching the customs gate" {
		t.Fatalf("seen: %q", d)
	}

	late := newDuel(t, Standard(1))
	late.put(You, town.Dock)
	late.do(watchVia("customs gate"))
	late.wait(10 * sec)
	late.doAs(Rival, walkVia("market stairs"))
	late.wait(20 * sec)
	if d := late.lookAs(Rival).Others[0].Doing; d != "keeping watch" {
		t.Fatalf("a rival who came in later should only see a watch, not its entrance: %q", d)
	}
	if strings.Contains(eventText(late.lookAs(Rival)), "customs gate") {
		t.Fatal("the late rival's events must not name the watched entrance")
	}
}

func TestResultShowsBothPlayersAndTheCatch(t *testing.T) {
	g := newDuel(t, Quick(1))
	g.put(You, town.Dock)
	g.put(Rival, town.Market)
	g.give(Rival)
	g.do(watchVia("market stairs"))
	g.wait(5 * sec)
	g.doAs(Rival, walkVia("market stairs"))
	g.wait(20 * sec)
	g.do(Action{Kind: Board})
	g.waitUntil(6 * time.Minute)

	you, rival := g.look().Outcome, g.lookAs(Rival).Outcome
	if you == nil || rival == nil || !you.Won || rival.Won {
		t.Fatalf("outcomes: you %+v, rival %+v", you, rival)
	}
	mine, theirs := strings.Join(you.Facts, " "), strings.Join(rival.Facts, " ")
	for _, want := range []string{"You boarded at 0:35.", "Your rival was in the Ferry Dock, not aboard.", "You caught your rival at the market stairs at 0:25"} {
		if !strings.Contains(mine, want) {
			t.Errorf("your facts lack %q: %v", want, you.Facts)
		}
	}
	for _, want := range []string{"Your rival boarded at 0:35.", "You were in the Ferry Dock, not aboard.", "Your rival caught you at the market stairs at 0:25"} {
		if !strings.Contains(theirs, want) {
			t.Errorf("the rival's facts lack %q: %v", want, rival.Facts)
		}
	}
	if !strings.Contains(rival.Headline, "your rival sailed with the relic") {
		t.Errorf("rival headline: %q", rival.Headline)
	}
}

func eventText(o Observation) string {
	var b strings.Builder
	for _, e := range o.Events {
		b.WriteString(e.Text + "\n")
	}
	return b.String()
}
