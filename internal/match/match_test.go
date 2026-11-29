package match

import (
	"strings"
	"testing"
	"time"

	"github.com/surajdataknight/last-ferry/internal/town"
)

func TestClockWaitsUntilYouAreReady(t *testing.T) {
	g := newGame(t, Standard(1))
	g.wait(time.Hour)
	o := g.look()
	if o.State != Waiting || o.Clock != 0 {
		t.Fatalf("before ready: state %s, clock %v", o.State, o.Clock)
	}
	if r := g.m.Do(You, Action{Kind: Search}); r.OK || !strings.Contains(r.Reason, "not started") {
		t.Fatalf("search before ready: %+v", r)
	}
	g.do(Action{Kind: Ready})
	g.wait(10 * time.Second)
	if o := g.look(); o.State != Running || o.Clock != 10*time.Second {
		t.Fatalf("after ready: state %s, clock %v", o.State, o.Clock)
	}
	if r := g.m.Do(You, Action{Kind: Ready}); r.OK {
		t.Fatal("a second ready should be refused")
	}
}

func TestBellRingsAndPorterLeavesWhileYouStandStill(t *testing.T) {
	g := newGame(t, Standard(1))
	g.do(Action{Kind: Ready})
	first := g.look().Bells[0]
	g.waitUntil(first + 19*time.Second)
	if g.heard("first bell") != 1 || g.heard("porter leaves") != 0 {
		t.Fatal("at the first bell: want the bell and the porter still here")
	}
	g.wait(time.Second)
	o := g.look()
	if g.heard("The porter leaves by the market stairs.") != 1 {
		t.Fatal("the porter should leave by the market stairs 20s after the first bell")
	}
	if o.Room.ID != town.Market || len(o.People) != 0 {
		t.Fatalf("you should still be in the market, alone; got %s with %v", o.Room.ID, o.People)
	}
	for _, op := range o.Options {
		if op.ID == "talk:porter" {
			t.Fatal("the porter is gone but can still be questioned")
		}
	}
}

func TestMoveTakesEffectWhenTheWalkEnds(t *testing.T) {
	g := newGame(t, Standard(1))
	g.do(Action{Kind: Ready})
	g.do(Action{Kind: Move, Dir: town.South})
	g.wait(19 * time.Second)
	if o := g.look(); o.Room.ID != town.Market || o.Doing == nil {
		t.Fatalf("19s into a 20s walk: in %s, doing %+v", o.Room.ID, o.Doing)
	}
	g.wait(time.Second)
	o := g.look()
	if o.Room.ID != town.Dock || o.ArrivedBy != "market stairs" || o.Doing != nil {
		t.Fatalf("after the walk: in %s by %q, doing %+v", o.Room.ID, o.ArrivedBy, o.Doing)
	}
}

func TestInvalidMoveLeavesYouInPlace(t *testing.T) {
	g := newGame(t, Standard(1))
	g.do(Action{Kind: Ready})
	for _, a := range []Action{{Kind: Move, Dir: town.East}, {Kind: Move, Via: "customs gate"}, {Kind: Move}} {
		r := g.m.Do(You, a)
		if r.OK {
			t.Fatalf("%+v from the market should be refused", a)
		}
		if a.Kind == Move && a.Dir == town.East && !strings.Contains(r.Reason, "You stay where you are") {
			t.Errorf("reason should say you stay: %q", r.Reason)
		}
	}
	if o := g.look(); o.Room.ID != town.Market || o.Doing != nil {
		t.Fatalf("after refused moves: in %s, doing %+v", o.Room.ID, o.Doing)
	}
}

func TestOneActionAtATime(t *testing.T) {
	g := newGame(t, Standard(1))
	g.do(Action{Kind: Ready})
	g.do(Action{Kind: Move, Dir: town.South})
	for _, a := range []Action{{Kind: Move, Dir: town.South}, {Kind: Move, Dir: town.North}, {Kind: Search}} {
		if r := g.m.Do(You, a); r.OK || !strings.Contains(r.Reason, "busy walking") {
			t.Fatalf("%+v while walking: %+v", a, r)
		}
	}
	g.wait(time.Minute)
	o := g.look()
	if o.Room.ID != town.Dock || g.heard("You come in by") != 1 {
		t.Fatalf("a repeated move must walk once: in %s, %d arrivals", o.Room.ID, g.heard("You come in by"))
	}
}

func TestTheRelicCanBeTakenOnce(t *testing.T) {
	g := newGame(t, Quick(seedFor(t, town.Customs)))
	g.do(Action{Kind: Ready})
	if r := g.m.Do(You, Action{Kind: Take}); r.OK {
		t.Fatal("take before finding the relic should be refused")
	}
	g.goTo(town.Customs)
	g.finish(Action{Kind: Search})
	g.do(Action{Kind: Take})
	if r := g.m.Do(You, Action{Kind: Take}); r.OK {
		t.Fatal("a second take while the first runs should be refused")
	}
	g.wait(time.Minute)
	if r := g.m.Do(You, Action{Kind: Take}); r.OK || !strings.Contains(r.Reason, "already carry") {
		t.Fatalf("take while carrying: %+v", r)
	}
	if !g.look().Carrying || g.heard("You take the relic") != 1 {
		t.Fatal("want the relic taken exactly once")
	}
}

func TestStopDropsTheActionWithoutEffect(t *testing.T) {
	g := newGame(t, Standard(1))
	g.do(Action{Kind: Ready})
	g.do(Action{Kind: Move, Dir: town.South})
	g.wait(10 * time.Second)
	g.do(Action{Kind: Stop})
	g.wait(time.Minute)
	if o := g.look(); o.Room.ID != town.Market || o.Doing != nil {
		t.Fatalf("a stopped walk moved you to %s", o.Room.ID)
	}
	if r := g.m.Do(You, Action{Kind: Stop}); r.OK {
		t.Fatal("stop with nothing in progress should be refused")
	}
	g.do(Action{Kind: Search})
}

func TestQuestioningSomeoneWhoWalksOff(t *testing.T) {
	g := newGame(t, Standard(1))
	g.do(Action{Kind: Ready})
	leaves := g.look().Bells[0] + 20*time.Second
	g.waitUntil(leaves - 5*time.Second)
	g.do(Action{Kind: Talk, Person: "porter"})
	g.wait(5 * time.Second)
	o := g.look()
	if o.Doing != nil || g.heard("walks off by the market stairs before answering you") != 1 {
		t.Fatalf("the porter left mid-question: doing %+v", o.Doing)
	}
	if len(o.Journal) != 1 {
		t.Fatalf("an unanswered question added to the journal: %+v", o.Journal)
	}
	if r := g.m.Do(You, Action{Kind: Talk, Person: "porter"}); r.OK || !strings.Contains(r.Reason, "not here") {
		t.Fatalf("questioning the absent porter: %+v", r)
	}
}

func TestJournalKeepsCluesOnce(t *testing.T) {
	g := newGame(t, Standard(1))
	g.do(Action{Kind: Ready})
	g.finish(Action{Kind: Talk, Person: "porter"})
	g.finish(Action{Kind: Talk, Person: "porter"})
	g.goTo(town.Inn)
	j := g.look().Journal
	if len(j) != 2 || j[1].From != "the porter" {
		t.Fatalf("want the opening line and one porter clue, got %+v", j)
	}
}

func TestMissedFerryFreezesTheResult(t *testing.T) {
	g := newGame(t, Quick(1))
	g.do(Action{Kind: Ready})
	g.goTo(town.Ropewalk)
	g.wait(10 * time.Minute)
	o := g.look()
	if o.State != Over || o.Outcome == nil || o.Outcome.Won {
		t.Fatalf("want a lost, finished match, got %s %+v", o.State, o.Outcome)
	}
	if !strings.Contains(o.Outcome.Headline, "sailed without you") || o.Clock != o.Departs {
		t.Fatalf("headline %q at %v", o.Outcome.Headline, o.Clock)
	}
	if !strings.Contains(strings.Join(o.Outcome.Facts, " "), "You were in the Ropewalk") {
		t.Fatalf("facts should say where you were: %v", o.Outcome.Facts)
	}
	if r := g.m.Do(You, Action{Kind: Move, Dir: town.South}); r.OK {
		t.Fatal("moves after departure should be refused")
	}
	if last := o.Events[len(o.Events)-1]; last.Tone != Final {
		t.Fatalf("the last event should be the result, got %+v", last)
	}
}

// TestBoardingAsSheSailsCounts finishes boarding at the exact moment of
// departure, and only looks an hour later, as a late timer would.
func TestBoardingAsSheSailsCounts(t *testing.T) {
	g := newGame(t, Quick(seedFor(t, town.Customs)))
	g.do(Action{Kind: Ready})
	g.goTo(town.Customs)
	g.finish(Action{Kind: Search})
	g.finish(Action{Kind: Take})
	g.goTo(town.Dock)
	o := g.look()
	g.waitUntil(o.Departs - g.m.cfg.Board)
	g.do(Action{Kind: Board})
	g.wait(time.Hour)
	o = g.look()
	if o.Outcome == nil || !o.Outcome.Won {
		t.Fatalf("boarding that ends as she sails should win, got %+v", o.Outcome)
	}
	if !strings.Contains(strings.Join(o.Outcome.Facts, " "), "You boarded at 6:00") {
		t.Fatalf("facts: %v", o.Outcome.Facts)
	}
}

func TestActionsThatWouldEndAfterDepartureAreRefused(t *testing.T) {
	g := newGame(t, Quick(1))
	g.do(Action{Kind: Ready})
	g.goTo(town.Dock)
	g.waitUntil(g.look().Departs - g.m.cfg.Board + time.Second)
	r := g.m.Do(You, Action{Kind: Board})
	if r.OK || !strings.Contains(r.Reason, "Too late: boarding the ferry takes 10s and the ferry sails in 0:09") {
		t.Fatalf("late boarding: %+v", r)
	}
	if g.look().Doing != nil {
		t.Fatal("a refused action must not be in progress")
	}
}

func TestObservationsShareNothingWithTheMatch(t *testing.T) {
	g := newGame(t, Standard(1))
	o := g.look()
	o.Journal[0].Text = "changed"
	o.Events[0].Text = "changed"
	o2 := g.look()
	if o2.Journal[0].Text == "changed" || o2.Events[0].Text == "changed" {
		t.Fatal("changing an observation changed the match")
	}
}

func TestEventsAfterTheCursor(t *testing.T) {
	g := newGame(t, Standard(1))
	cursor := g.look().Cursor
	g.do(Action{Kind: Ready})
	o, _ := g.m.Observe(You, cursor)
	if len(o.Events) != 1 || !strings.HasPrefix(o.Events[0].Text, "The clock is running") {
		t.Fatalf("events after the cursor: %+v", o.Events)
	}
	if o.Events[0].Seq != cursor+1 || o.Cursor != cursor+1 {
		t.Fatalf("seq %d, cursor %d, want %d", o.Events[0].Seq, o.Cursor, cursor+1)
	}
}

func TestBadConfigIsRefused(t *testing.T) {
	for _, c := range []Config{{Length: 3 * time.Minute}, {Length: 2 * time.Hour}, {Length: 10 * time.Minute}} {
		if _, err := New(c, NewFakeClock()); err == nil {
			t.Errorf("config %+v should be refused", c)
		}
	}
}
