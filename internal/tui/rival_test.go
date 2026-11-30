package tui

import (
	"cmp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/surajdataknight/last-ferry/internal/match"
)

func TestWatchRowsShowEntranceTimeAndEnd(t *testing.T) {
	r := newDuelRig(t, match.Standard(1), 100, 30)
	r.press("r", "s")
	r.wait(20 * time.Second)
	out := r.screen()
	for _, want := range []string{"c  watch the customs gate", "c  watch the market stairs", "10s, ends 1:30"} {
		if !strings.Contains(out, want) {
			t.Errorf("screen lacks %q:\n%s", want, out)
		}
	}
	for i, row := range strings.Split(out, "\n") {
		if w := ansi.StringWidth(row); w > 100 {
			t.Errorf("row %d is %d wide: %q", i, w, row)
		}
	}
}

func TestCPicksAnEntranceAndEnterWatches(t *testing.T) {
	r := newDuelRig(t, match.Standard(1), 100, 30)
	r.press("r", "s")
	r.wait(20 * time.Second)
	r.press("c")
	if r.m.sel != "watch:customs gate" {
		t.Fatalf("c should pick the first entrance, got %q", r.m.sel)
	}
	r.press("c")
	if r.m.sel != "watch:market stairs" {
		t.Fatalf("c again should pick the next entrance, got %q", r.m.sel)
	}
	r.press("enter")
	if top := strings.Split(r.screen(), "\n")[0]; !strings.Contains(top, "getting ready to watch 10s") {
		t.Fatalf("header while getting ready: %q", top)
	}
	r.wait(10 * time.Second)
	if top := strings.Split(r.screen(), "\n")[0]; !strings.Contains(top, "watching 60s") {
		t.Fatalf("header once set: %q", top)
	}
	if !strings.Contains(r.screen(), "Now watching the market stairs") {
		t.Fatalf("the actions box should say what you watch:\n%s", r.screen())
	}

	solo := newRig(t, match.Standard(1), 100, 30)
	solo.press("r", "c")
	if !solo.fed("no entrance to watch") {
		t.Fatal("c in a solo match should say there is nothing to watch")
	}
}

func TestRivalShowsInTheRoomAndTheFeed(t *testing.T) {
	r := newDuelRig(t, match.Standard(1), 100, 30)
	r.press("r")
	if !strings.Contains(r.screen(), "your rival") {
		t.Fatalf("the rival starts in the market with you:\n%s", r.screen())
	}
	r.rival(match.Action{Kind: match.Move, Via: "inn door"})
	if line := r.m.peopleLine(); !strings.Contains(line, "your rival (setting off by the inn door)") {
		t.Fatalf("the room should show the rival setting off: %q", line)
	}
	if !r.fed("Your rival sets off by the inn door.") {
		t.Fatal("the feed should say the rival set off")
	}
	r.wait(10 * time.Second)
	if out := r.screen(); strings.Contains(out, "your rival (") {
		t.Fatalf("the rival is in the inn now, out of sight:\n%s", out)
	}
}

// found on the real 44x14 screen: at the dock the actions filled the screen
// and the slip-past message showed only its first line.
func TestShortScreenShowsAllOfTheSlipPastMessage(t *testing.T) {
	r := newDuelRig(t, match.Standard(1), 44, 14) // seed 1: the customs house
	r.press("r")
	r.rival(match.Action{Kind: match.Move, Via: "market stairs"})
	r.press("s")
	r.wait(20 * time.Second)
	r.press("e")
	r.wait(20 * time.Second)
	r.rival(match.Action{Kind: match.Watch, Via: "market stairs"})
	r.press("f")
	r.wait(30 * time.Second)
	r.press("g")
	r.wait(5 * time.Second)
	r.press("s")
	r.wait(20 * time.Second)
	if !r.fed("you slip past with the relic") {
		t.Fatal("set-up: you should slip past the watch by the customs gate")
	}
	out := r.screen()
	rows, newest := r.m.paneRows(44 - boxChrome)
	for _, row := range rows[newest:] {
		if !strings.Contains(out, strings.TrimSpace(ansi.Strip(row))) {
			t.Fatalf("the newest event is cut off; missing %q:\n%s", strings.TrimSpace(ansi.Strip(row)), out)
		}
	}
	if !strings.Contains(out, "> e  customs gate") {
		t.Fatalf("the short screen should keep the pick:\n%s", out)
	}
}

func TestShortScreenSaysWhenActionsAreHidden(t *testing.T) {
	r := newDuelRig(t, match.Standard(1), 44, 14)
	r.press("r")
	out := r.screen()
	if !strings.Contains(out, "Fish Market · rival here") || !strings.Contains(out, "more") {
		t.Fatalf("the market has 8 actions; a 14-row screen shows 4 and says more are hidden:\n%s", out)
	}
	for range 6 {
		r.press("down")
	}
	if out := r.screen(); !strings.Contains(out, "> c  watch market stairs  10s, ends 1:10") {
		t.Fatalf("the list should scroll to keep the pick in view, with the watch's end time:\n%s", out)
	}
	if rows := strings.Split(r.screen(), "\n"); len(rows) > 14 {
		t.Fatalf("screen is %d rows on a 14-row terminal", len(rows))
	}
}

// found on the real 44x14 screen: the catch message ran to five lines and
// lost "the relic is yours". Every watch message must show whole there.
func TestShortScreenShowsEveryWatchMessageWhole(t *testing.T) {
	type step struct {
		at    time.Duration
		rival bool
		a     match.Action
	}
	walk := func(via string) match.Action { return match.Action{Kind: match.Move, Via: via} }
	watch := func(via string) match.Action { return match.Action{Kind: match.Watch, Via: via} }
	search, take := match.Action{Kind: match.Search}, match.Action{Kind: match.Take}
	// seed 1 hides the relic in the customs house: the dock, then the
	// customs gate, a search and a take have it in hand at 1:15.
	fetch := func(rival bool) []step {
		return []step{{0, rival, walk("market stairs")}, {20 * time.Second, rival, walk("customs gate")},
			{40 * time.Second, rival, search}, {70 * time.Second, rival, take}, {75 * time.Second, rival, walk("customs gate")}}
	}
	cases := []struct {
		name  string
		steps []step
		want  string
	}{
		{"you catch", append(fetch(true), step{0, false, walk("market stairs")}, step{60 * time.Second, false, watch("customs gate")}), "It is yours now."},
		{"you are caught", append(fetch(false), step{0, true, walk("market stairs")}, step{60 * time.Second, true, watch("customs gate")}), "takes the relic from you"},
		{"you miss", append(fetch(true), step{0, false, walk("market stairs")}, step{60 * time.Second, false, watch("market stairs")}), "Missed:"},
		{"you are too early", append(fetch(true), step{0, false, walk("market stairs")}, step{90 * time.Second, false, watch("customs gate")}), "Too early:"},
		{"you get through early", append(fetch(false), step{0, true, walk("market stairs")}, step{90 * time.Second, true, watch("customs gate")}), "you get through with the relic"},
		{"you slip past", append(fetch(false), step{0, true, walk("market stairs")}, step{60 * time.Second, true, watch("market stairs")}), "you slip past with the relic"},
		{"empty-handed", []step{{0, false, walk("market stairs")}, {20 * time.Second, false, watch("market stairs")}, {40 * time.Second, true, walk("market stairs")}}, "You keep watching."},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := newDuelRig(t, match.Standard(1), 44, 14)
			r.press("r")
			steps := slices.Clone(c.steps)
			slices.SortStableFunc(steps, func(a, b step) int { return cmp.Compare(a.at, b.at) })
			for _, s := range steps {
				r.wait(s.at - r.m.obs.Clock)
				who := match.You
				if s.rival {
					who = match.Rival
				}
				if res, err := r.host.Do(r.ctx, who, s.a); err != nil || !res.OK {
					t.Fatalf("%s at %v: %+v: %v %s", who, s.at, s.a, err, res.Reason)
				}
			}
			r.wait(2*time.Minute - r.m.obs.Clock)
			if !r.fed(c.want) {
				t.Fatalf("set-up: you should hear %q", c.want)
			}
			for _, l := range r.m.feed {
				if !strings.Contains(l.text, c.want) {
					continue
				}
				if rows := hang(clock(l.at)+"  ", l.text, 44-boxChrome); len(rows) > minEvents {
					t.Fatalf("%q takes %d rows at 44 columns; a short screen shows %d", l.text, len(rows), minEvents)
				}
			}
		})
	}
}

// found on the real screen: with the watch rule the help ran off the foot of
// a 100x30 screen.
func TestHelpFitsTheScreen(t *testing.T) {
	r := newDuelRig(t, match.Standard(1), 100, 30)
	r.press("r", "?")
	rows := strings.Split(r.screen(), "\n")
	if len(rows) > 30 {
		t.Fatalf("help is %d rows on a 30-row screen", len(rows))
	}
	if out := strings.Join(rows, "\n"); !strings.Contains(out, "a rival who comes in by that entrance with the relic") ||
		!strings.Contains(out, "c           pick the next entrance to watch") {
		t.Fatalf("the whole help should show:\n%s", out)
	}
}

func TestShortScreenWithRivalKeepsClockAndPick(t *testing.T) {
	r := newDuelRig(t, match.Standard(1), 44, 14)
	r.press("r", "s")
	r.wait(20 * time.Second)
	r.press("c")
	rows := strings.Split(r.screen(), "\n")
	if len(rows) > 14 {
		t.Fatalf("screen is %d rows on a 14-row terminal", len(rows))
	}
	out := strings.Join(rows, "\n")
	if !strings.Contains(rows[0], "to the ferry") || !strings.Contains(out, "> c  watch customs gate   10s, ends 1:30") {
		t.Fatalf("a short screen should keep the clock and the picked watch:\n%s", out)
	}
	for i, row := range rows {
		if w := ansi.StringWidth(row); w > 44 {
			t.Errorf("row %d is %d wide: %q", i, w, row)
		}
	}
}
