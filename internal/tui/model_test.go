package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/surajdataknight/last-ferry/internal/town"
)

func press(t *testing.T, m Model, keys ...tea.KeyPressMsg) Model {
	t.Helper()
	for _, k := range keys {
		next, _ := m.Update(k)
		m = next.(Model)
	}
	return m
}

func letter(r rune) tea.KeyPressMsg { return tea.KeyPressMsg{Code: r, Text: string(r)} }

var (
	enter = tea.KeyPressMsg{Code: tea.KeyEnter}
	down  = tea.KeyPressMsg{Code: tea.KeyDown}
)

func screen(m Model) string { return ansi.Strip(m.View().Content) }

func TestCompassKeysWalkBothRoutesToTheDock(t *testing.T) {
	m := New(town.Port(), town.Market)
	m = press(t, m, letter('s'))
	if m.At() != town.Dock || m.arrivedBy != "market stairs" {
		t.Fatalf("market, south: got %s by %q", m.At(), m.arrivedBy)
	}

	m = New(town.Port(), town.Market)
	m = press(t, m, letter('n'), letter('e'), letter('s'), letter('s'))
	if m.At() != town.Dock || m.arrivedBy != "customs gate" {
		t.Fatalf("long way: got %s by %q", m.At(), m.arrivedBy)
	}
	if got := clock(m.walked); got != "2:00" {
		t.Fatalf("long way walked %s, want 2:00", got)
	}
}

func TestInvalidMoveLeavesPlayerInPlace(t *testing.T) {
	m := press(t, New(town.Port(), town.Market), letter('s'))
	walked := m.walked
	m = press(t, m, letter('n'))
	if m.At() != town.Dock {
		t.Fatalf("north from the dock moved the player to %s", m.At())
	}
	if m.walked != walked {
		t.Fatalf("a failed move added walk time: %v -> %v", walked, m.walked)
	}
	last := m.feed[len(m.feed)-1]
	if !last.warn || !strings.Contains(last.text, "no way north from the Ferry Dock") {
		t.Fatalf("feed should explain the failed move, got %q", last.text)
	}
}

func TestPickAnExitWithArrowsAndEnter(t *testing.T) {
	m := New(town.Port(), town.Market)
	// market exits in compass order: north (net alley), south (market stairs), west (inn door)
	m = press(t, m, down, enter)
	if m.At() != town.Dock {
		t.Fatalf("second exit from the market should be the market stairs, got %s", m.At())
	}
	if m.sel != 0 {
		t.Fatalf("selection should reset in a new room, got %d", m.sel)
	}
	m = press(t, m, down, down, down, down)
	if m.sel != 1 {
		t.Fatalf("selection should stop at the last exit, got %d", m.sel)
	}
}

func TestScreenShowsRoomExitsAndEntrance(t *testing.T) {
	for _, width := range []int{120, 50} {
		m := New(town.Port(), town.Market)
		next, _ := m.Update(tea.WindowSizeMsg{Width: width, Height: 30})
		m = press(t, next.(Model), letter('s'))
		out := screen(m)
		for _, want := range []string{"Ferry Dock", "market stairs → Fish Market", "customs gate → Customs House", "You came in by the market stairs."} {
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

func TestNarrowScreenKeepsExitsNearTheTop(t *testing.T) {
	m := New(town.Port(), town.Market)
	next, _ := m.Update(tea.WindowSizeMsg{Width: 40, Height: 12})
	rows := strings.Split(screen(next.(Model)), "\n")
	top := strings.Join(rows[:min(8, len(rows))], "\n")
	for _, want := range []string{"Fish Market", "net alley", "market stairs", "inn door"} {
		if !strings.Contains(top, want) {
			t.Errorf("first rows of a 40x12 screen lack %q:\n%s", want, top)
		}
	}
}

func TestShortScreenStillShowsTheLatestEvent(t *testing.T) {
	m := New(town.Port(), town.Market)
	next, _ := m.Update(tea.WindowSizeMsg{Width: 44, Height: 14})
	m = press(t, next.(Model), letter('s'), letter('n'))
	rows := strings.Split(screen(m), "\n")
	if len(rows) > 14 {
		t.Fatalf("screen is %d rows on a 14-row terminal:\n%s", len(rows), strings.Join(rows, "\n"))
	}
	if out := strings.Join(rows, "\n"); !strings.Contains(out, "You stay where") {
		t.Fatalf("the failed-move message is off screen:\n%s", out)
	}
}

func TestQuitKeys(t *testing.T) {
	for _, k := range []tea.KeyPressMsg{letter('q'), {Code: 'c', Mod: tea.ModCtrl}} {
		_, cmd := New(town.Port(), town.Market).Update(k)
		if cmd == nil {
			t.Fatalf("%s should quit", k)
		}
		if _, ok := cmd().(tea.QuitMsg); !ok {
			t.Fatalf("%s should send QuitMsg", k)
		}
	}
}
