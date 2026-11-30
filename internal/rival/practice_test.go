package rival

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/surajdataknight/last-ferry/internal/match"
	"github.com/surajdataknight/last-ferry/internal/town"
)

const sec = time.Second

// duel is a quick match against the practice rival on a fake clock. The
// rival looks and acts once every match second.
type duel struct {
	t *testing.T
	m *match.Match
	c *match.FakeClock
	b *Practice
}

func newDuel(t *testing.T, hide town.RoomID) *duel {
	t.Helper()
	seed := int64(0)
	for s := int64(1); s < 1000 && seed == 0; s++ {
		if match.HidingPlace(s) == hide {
			seed = s
		}
	}
	c := match.NewFakeClock()
	m, err := match.New(match.Quick(seed), c, match.You, match.Rival)
	if err != nil {
		t.Fatal(err)
	}
	d := &duel{t: t, m: m, c: c, b: NewPractice(hide)}
	d.rival()
	d.do(match.Action{Kind: match.Ready})
	if d.you().State != match.Running {
		t.Fatal("the practice rival should ready itself")
	}
	return d
}

func (d *duel) look(id match.PlayerID) match.Observation {
	d.t.Helper()
	o, err := d.m.Observe(id, 0)
	if err != nil {
		d.t.Fatal(err)
	}
	return o
}

func (d *duel) you() match.Observation { return d.look(match.You) }

func (d *duel) do(a match.Action) {
	d.t.Helper()
	if r := d.m.Do(match.You, a); !r.OK {
		d.t.Fatalf("%+v refused: %s", a, r.Reason)
	}
}

func (d *duel) rival() {
	if a := d.b.Next(d.look(match.Rival)); a != nil {
		d.m.Do(match.Rival, *a)
	}
}

// until runs the match a second at a time up to match time at.
func (d *duel) until(at time.Duration) {
	for o := d.you(); o.State == match.Running && o.Clock < at; o = d.you() {
		d.c.Advance(sec)
		d.rival()
	}
}

// walk sends you through passages one after another, each as soon as the
// last one is done.
func (d *duel) walk(vias ...string) {
	d.t.Helper()
	for _, via := range vias {
		d.do(match.Action{Kind: match.Move, Via: via})
		d.until(d.you().Doing.Ends)
	}
}

func (d *duel) heard(id match.PlayerID, text string) bool {
	for _, e := range d.look(id).Events {
		if strings.Contains(e.Text, text) {
			return true
		}
	}
	return false
}

func TestPracticeRivalWaitsForTheFirstBellThenFetchesAndBoards(t *testing.T) {
	d := newDuel(t, town.Ropewalk)
	d.until(2*time.Minute - sec)
	if r := d.look(match.Rival); r.Room.ID != town.Market || r.Doing != nil {
		t.Fatalf("before the first bell the rival waits in the market: %s, %+v", r.Room.ID, r.Doing)
	}
	d.until(6 * time.Minute)
	r := d.look(match.Rival)
	if r.Outcome == nil || !r.Outcome.Won || r.ArrivedBy != "market stairs" {
		t.Fatalf("the rival should sail with the relic, by the quickest way: %+v by %q", r.Outcome, r.ArrivedBy)
	}
	if !d.heard(match.You, "Your rival sets off by the net alley.") {
		t.Fatal("you stood in the market and should have seen the rival set off")
	}
	if o := d.you().Outcome; o == nil || !strings.Contains(o.Headline, "your rival sailed with the relic") {
		t.Fatalf("your result: %+v", o)
	}
}

func TestPracticeRivalCanBeCaughtOnTheQuickestWay(t *testing.T) {
	d := newDuel(t, town.Ropewalk)
	d.walk("market stairs")
	d.until(3*time.Minute + 10*sec)
	d.do(match.Action{Kind: match.Watch, Via: "market stairs"})
	d.until(4*time.Minute + 30*sec)
	if !d.you().Carrying {
		t.Fatal("watching the market stairs should catch the rival")
	}
	d.do(match.Action{Kind: match.Board})
	d.until(6 * time.Minute)
	if o := d.you().Outcome; o == nil || !o.Won {
		t.Fatalf("you should win: %+v", o)
	}
}

func TestPracticeRivalWatchesWhenTheRelicIsGone(t *testing.T) {
	setup := func(t *testing.T) *duel {
		d := newDuel(t, town.Ropewalk)
		d.walk("net alley")
		d.do(match.Action{Kind: match.Search})
		d.until(d.you().Doing.Ends)
		d.do(match.Action{Kind: match.Take})
		d.until(2*time.Minute + 31*sec)
		if !d.heard(match.You, "Your rival comes in by the net alley.") {
			t.Fatal("set-up: the rival should come to the ropewalk at the first bell")
		}
		return d
	}

	t.Run("the long way slips past", func(t *testing.T) {
		d := setup(t)
		d.walk("towpath", "bridge road", "customs gate")
		if !d.you().Carrying || !d.heard(match.You, "not on the customs gate: you slip past") {
			t.Fatal("the rival should be watching the market stairs, and you slip past")
		}
		d.do(match.Action{Kind: match.Board})
		d.until(6 * time.Minute)
		if o := d.you().Outcome; o == nil || !o.Won {
			t.Fatalf("you should win: %+v", o)
		}
	})

	t.Run("the quickest way is watched", func(t *testing.T) {
		d := setup(t)
		d.until(3*time.Minute + 35*sec)
		d.walk("net alley", "market stairs")
		if d.you().Carrying || !d.heard(match.You, "Your rival was watching the market stairs") {
			t.Fatal("the rival should catch you at the market stairs")
		}
		d.until(6 * time.Minute)
		if o := d.look(match.Rival).Outcome; o == nil || !o.Won {
			t.Fatalf("the rival should win: %+v", o)
		}
	})
}

func TestPracticeRivalKeepsOffAWatchItSawPrepared(t *testing.T) {
	running := func(room town.RoomID) match.Observation {
		return match.Observation{State: match.Running, Clock: 3 * time.Minute, Room: town.Room{ID: room},
			Bells: []time.Duration{2 * time.Minute, 4 * time.Minute, 5 * time.Minute}}
	}
	plain := NewPractice(town.Ropewalk)
	o := running(town.Ropewalk)
	o.Carrying = true
	if a := plain.Next(o); a == nil || a.Via != "net alley" {
		t.Fatalf("with the relic and no watch seen, the quickest way: %+v", a)
	}

	b := NewPractice(town.Ropewalk)
	seen := running(town.Dock)
	seen.Others = []match.Seen{{ID: match.You, Watching: "market stairs"}}
	seen.Doing = &match.Doing{Kind: match.Search}
	b.Next(seen)
	if a := b.Next(o); a == nil || a.Via != "towpath" {
		t.Fatalf("having seen the market stairs watched, the long way: %+v", a)
	}
}

func TestPlayRunsAgainstTheHostAndStops(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	m, err := match.New(match.Quick(1), match.NewFakeClock(), match.You, match.Rival)
	if err != nil {
		t.Fatal(err)
	}
	host := match.Run(ctx, m)
	done := make(chan struct{})
	go func() {
		Play(ctx, host, match.Rival, NewPractice(match.HidingPlace(1)), time.Millisecond)
		close(done)
	}()
	deadline := time.After(5 * time.Second)
	for {
		if _, err := host.Do(ctx, match.You, match.Action{Kind: match.Ready}); err != nil {
			t.Fatal(err)
		}
		o, err := host.Observe(ctx, match.You, 0)
		if err != nil {
			t.Fatal(err)
		}
		if o.State == match.Running {
			break
		}
		select {
		case <-deadline:
			t.Fatal("the rival never got ready")
		case <-time.After(time.Millisecond):
		}
	}
	cancel()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("Play did not stop on cancel")
	}
}
