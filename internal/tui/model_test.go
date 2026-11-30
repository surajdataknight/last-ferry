package tui

import (
	"context"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/surajdataknight/last-ferry/internal/match"
	"github.com/surajdataknight/last-ferry/internal/town"
)

// rig is a dashboard on a real host with a fake clock.
type rig struct {
	t     *testing.T
	m     Model
	clock *match.FakeClock
	ctx   context.Context
	host  *match.Host
}

func newRig(t *testing.T, cfg match.Config, w, h int, players ...match.PlayerID) *rig {
	t.Helper()
	clock := match.NewFakeClock()
	mt, err := match.New(cfg, clock, players...)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	host := match.Run(ctx, mt)
	r := &rig{t: t, clock: clock, ctx: ctx, host: host, m: New(ctx, host, match.You)}
	r.send(tea.WindowSizeMsg{Width: w, Height: h})
	return r
}

// newDuelRig is a match against a rival the test moves by hand; the rival
// is ready.
func newDuelRig(t *testing.T, cfg match.Config, w, h int) *rig {
	t.Helper()
	r := newRig(t, cfg, w, h, match.You, match.Rival)
	r.rival(match.Action{Kind: match.Ready})
	return r
}

func (r *rig) rival(a match.Action) {
	r.t.Helper()
	res, err := r.host.Do(r.ctx, match.Rival, a)
	if err != nil || !res.OK {
		r.t.Fatalf("rival %+v: %v %s", a, err, res.Reason)
	}
	r.send(tickMsg{})
}

func (r *rig) send(msg tea.Msg) tea.Cmd {
	next, cmd := r.m.Update(msg)
	r.m = next.(Model)
	return cmd
}

func key(k string) tea.KeyPressMsg {
	switch k {
	case "enter":
		return tea.KeyPressMsg{Code: tea.KeyEnter}
	case "down":
		return tea.KeyPressMsg{Code: tea.KeyDown}
	case "up":
		return tea.KeyPressMsg{Code: tea.KeyUp}
	case "tab":
		return tea.KeyPressMsg{Code: tea.KeyTab}
	case "ctrl+c":
		return tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}
	}
	return tea.KeyPressMsg{Code: []rune(k)[0], Text: k}
}

func (r *rig) press(keys ...string) tea.Cmd {
	var cmd tea.Cmd
	for _, k := range keys {
		cmd = r.send(key(k))
	}
	return cmd
}

// wait moves the clock and lets the dashboard refresh, as its tick would.
func (r *rig) wait(d time.Duration) {
	r.clock.Advance(d)
	r.send(tickMsg{})
}

func (r *rig) screen() string { return ansi.Strip(r.m.View().Content) }

func (r *rig) fed(text string) bool {
	for _, l := range r.m.feed {
		if strings.Contains(l.text, text) {
			return true
		}
	}
	return false
}

func (r *rig) at() town.RoomID { return r.m.obs.Room.ID }

func TestCompassKeysWalkBothRoutesToTheDock(t *testing.T) {
	r := newRig(t, match.Standard(1), 120, 30)
	r.press("r", "s")
	r.wait(20 * time.Second)
	if r.at() != town.Dock || r.m.obs.ArrivedBy != "market stairs" {
		t.Fatalf("market, south: got %s by %q", r.at(), r.m.obs.ArrivedBy)
	}

	r = newRig(t, match.Standard(1), 120, 30)
	r.press("r")
	for _, step := range []struct {
		key  string
		walk time.Duration
	}{{"n", 30 * time.Second}, {"e", 40 * time.Second}, {"s", 30 * time.Second}, {"s", 20 * time.Second}} {
		r.press(step.key)
		r.wait(step.walk)
	}
	if r.at() != town.Dock || r.m.obs.ArrivedBy != "customs gate" {
		t.Fatalf("long way: got %s by %q", r.at(), r.m.obs.ArrivedBy)
	}
	if got := clock(r.m.obs.Clock); got != "2:00" {
		t.Fatalf("long way took %s, want 2:00", got)
	}
}

func TestInvalidMoveLeavesPlayerInPlace(t *testing.T) {
	r := newRig(t, match.Standard(1), 120, 30)
	r.press("r", "s")
	r.wait(20 * time.Second)
	r.press("n")
	if r.at() != town.Dock || r.m.obs.Doing != nil {
		t.Fatalf("north from the dock: in %s, doing %+v", r.at(), r.m.obs.Doing)
	}
	last := r.m.feed[len(r.m.feed)-1]
	if last.tone != match.Warn || !strings.Contains(last.text, "no way north from the Ferry Dock") {
		t.Fatalf("feed should explain the failed move, got %q", last.text)
	}
}

func TestKeysWaitForTheClock(t *testing.T) {
	r := newRig(t, match.Standard(1), 120, 30)
	r.press("s")
	r.wait(time.Minute)
	if r.at() != town.Market || !r.fed("press r when you are ready") {
		t.Fatalf("a move before the clock started: in %s", r.at())
	}
}

func TestPickAnActionWithArrowsAndEnter(t *testing.T) {
	r := newRig(t, match.Standard(1), 120, 30)
	r.press("r")
	// market options: net alley, market stairs, inn door, question the porter, search
	r.press("down", "enter")
	r.wait(20 * time.Second)
	if r.at() != town.Dock {
		t.Fatalf("the second option in the market should be the market stairs, got %s", r.at())
	}
	if r.m.sel != "move:customs gate" { // dock exits in compass order: east, then west
		t.Fatalf("a new room should pick its first option, got %q", r.m.sel)
	}
	r.press("down", "down", "down", "down", "down", "down")
	if r.m.sel != "board" {
		t.Fatalf("the pick should stop at the last option, got %q", r.m.sel)
	}
}

func TestPickFollowsTheOptionNotTheRow(t *testing.T) {
	r := newRig(t, match.Standard(1), 120, 30)
	r.press("r", "down", "down", "down", "down")
	if r.m.sel != "search" {
		t.Fatalf("want search picked, got %q", r.m.sel)
	}
	r.wait(r.m.obs.Bells[0] + 20*time.Second) // the porter leaves; the rows shift up
	if r.m.sel != "search" {
		t.Fatalf("the pick moved to %q when the porter left", r.m.sel)
	}
}

// TestPickClearsWhenThePersonLeaves: you are about to question the porter;
// he walks off and the lamplighter walks in. Enter must not question the
// lamplighter.
func TestPickClearsWhenThePersonLeaves(t *testing.T) {
	r := newRig(t, match.Standard(1), 120, 30)
	r.press("r", "t")
	if r.m.sel != "talk:porter" {
		t.Fatalf("t should pick the porter, got %q", r.m.sel)
	}
	r.wait(r.m.obs.Bells[0] + 80*time.Second)
	if r.m.sel != "" || !r.fed("The porter left before you could question them") {
		t.Fatalf("after the porter left: pick %q", r.m.sel)
	}
	if len(r.m.obs.People) != 1 || r.m.obs.People[0].ID != "lamplighter" {
		t.Fatalf("the lamplighter should be here now, got %+v", r.m.obs.People)
	}
	r.press("enter")
	if r.m.obs.Doing != nil || !r.fed("Nothing is picked") {
		t.Fatalf("enter with nothing picked started %+v", r.m.obs.Doing)
	}
}

func TestBellShowsInTheHeader(t *testing.T) {
	r := newRig(t, match.Standard(1), 100, 30)
	r.press("r")
	r.wait(r.m.obs.Bells[0])
	if top := strings.Split(r.screen(), "\n")[0]; !strings.Contains(top, "FIRST BELL") || !strings.Contains(top, "10:00 to the ferry") {
		t.Fatalf("header at the first bell: %q", top)
	}
	r.wait(25 * time.Second)
	if top := strings.Split(r.screen(), "\n")[0]; strings.Contains(top, "BELL") {
		t.Fatalf("the bell should leave the header after a while: %q", top)
	}
}

func TestScreenShowsRoomActionsAndEntrance(t *testing.T) {
	for _, width := range []int{120, 50} {
		r := newRig(t, match.Standard(1), width, 30)
		r.press("r", "s")
		r.wait(20 * time.Second)
		out := r.screen()
		for _, want := range []string{"to the ferry", "Ferry Dock", "market stairs → Fish Market", "customs gate → Customs House",
			"board the ferry", "You came in by the market stairs.", "You carry nothing."} {
			if !strings.Contains(out, want) {
				t.Errorf("width %d: screen lacks %q:\n%s", width, want, out)
			}
		}
		for i, row := range strings.Split(out, "\n") {
			if w := ansi.StringWidth(row); w > width {
				t.Errorf("width %d: row %d is %d wide: %q", width, i, w, row)
			}
		}
	}
}

func TestNarrowScreenKeepsClockAndActionsNearTheTop(t *testing.T) {
	r := newRig(t, match.Standard(1), 40, 12)
	r.press("r")
	rows := strings.Split(r.screen(), "\n")
	if len(rows) > 12 {
		t.Fatalf("screen is %d rows on a 12-row terminal", len(rows))
	}
	if !strings.Contains(rows[0], "15:00 to the ferry") {
		t.Errorf("the clock should open the first row: %q", rows[0])
	}
	top := strings.Join(rows[:min(8, len(rows))], "\n")
	for _, want := range []string{"Fish Market", "net alley", "market stairs", "inn door", "question the porter"} {
		if !strings.Contains(top, want) {
			t.Errorf("first rows of a 40x12 screen lack %q:\n%s", want, top)
		}
	}
}

func TestShortScreenStillShowsTheLatestEvent(t *testing.T) {
	r := newRig(t, match.Standard(1), 44, 14)
	r.press("r", "s")
	r.wait(20 * time.Second)
	r.press("n")
	rows := strings.Split(r.screen(), "\n")
	if len(rows) > 14 {
		t.Fatalf("screen is %d rows on a 14-row terminal:\n%s", len(rows), strings.Join(rows, "\n"))
	}
	if out := strings.Join(rows, "\n"); !strings.Contains(out, "You stay where") {
		t.Fatalf("the failed-move message is off screen:\n%s", out)
	}
}

// found on the real 44x14 screen: a long newest event showed only its tail.
func TestShortScreenShowsHowTheNewestEventStarts(t *testing.T) {
	r := newRig(t, match.Standard(1), 44, 14)
	if out := r.screen(); !strings.Contains(out, "0:00  You are in the Fish Market.") {
		t.Fatalf("the newest event's first line is off screen:\n%s", out)
	}
	r.press("r")
	if out := r.screen(); !strings.Contains(out, "0:00  The clock is running.") {
		t.Fatalf("the newest event's first line is off screen:\n%s", out)
	}
}

func TestMissedFerryShowsTheResult(t *testing.T) {
	r := newRig(t, match.Quick(1), 100, 30)
	r.press("r")
	r.wait(7 * time.Minute)
	out := r.screen()
	for _, want := range []string{"the ferry has sailed", "YOU LOSE", "sailed without you", "The relic was hidden in the"} {
		if !strings.Contains(out, want) {
			t.Errorf("result screen lacks %q:\n%s", want, out)
		}
	}

	// found on the real 44x14 screen: a lone box border hung under the result
	r = newRig(t, match.Quick(1), 44, 14)
	r.press("r")
	r.wait(7 * time.Minute)
	rows := strings.Split(r.screen(), "\n")
	if last := rows[len(rows)-1]; len(rows) > 14 || strings.HasPrefix(last, "╭") {
		t.Fatalf("44x14 result screen ends badly (%d rows):\n%s", len(rows), strings.Join(rows, "\n"))
	}
	if !strings.Contains(r.screen(), "YOU LOSE") {
		t.Fatalf("44x14 result screen lacks the verdict:\n%s", r.screen())
	}
}

func TestJournalAndHelp(t *testing.T) {
	r := newRig(t, match.Standard(1), 100, 30)
	r.press("tab")
	if out := r.screen(); !strings.Contains(out, "Journal") || !strings.Contains(out, "word on the quay: The relic is hidden in") {
		t.Fatalf("journal pane:\n%s", out)
	}
	r.press("?")
	if out := r.screen(); !strings.Contains(out, "finishes as she sails still counts") {
		t.Fatalf("help should state the departure rule:\n%s", out)
	}
}

func TestQuitAsksDuringAMatch(t *testing.T) {
	quits := func(cmd tea.Cmd) bool {
		if cmd == nil {
			return false
		}
		_, ok := cmd().(tea.QuitMsg)
		return ok
	}
	r := newRig(t, match.Standard(1), 100, 30)
	if !quits(r.press("q")) {
		t.Fatal("q before the clock starts should quit")
	}
	r.press("r")
	if quits(r.press("q")) || !strings.Contains(r.screen(), "Quit the match?") {
		t.Fatal("q during a match should ask first")
	}
	if quits(r.press("n")) || r.m.quitting {
		t.Fatal("any key but y should go back")
	}
	r.press("q")
	if !quits(r.press("y")) {
		t.Fatal("y should quit")
	}
	if !quits(r.press("ctrl+c")) {
		t.Fatal("ctrl+c should always quit")
	}
}
