// Package tui is the keyboard-driven terminal dashboard.
package tui

import (
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/surajdataknight/last-ferry/internal/town"
)

type line struct {
	text string
	warn bool
}

// Model is the Bubble Tea model for walking the town.
type Model struct {
	town      *town.Town
	at        town.RoomID
	arrivedBy string
	walked    time.Duration

	sel    int
	feed   []line
	scroll int
	help   bool

	width, height int
}

// New starts a walker in the given room.
func New(t *town.Town, start town.RoomID) Model {
	m := Model{town: t, at: start, width: 80, height: 24}
	m.log(false, "Milestone 1: walk the town. No clock, relic or rival yet; press ? for keys.")
	m.log(false, fmt.Sprintf("You are in the %s. The ferry dock has two ways in: the market stairs and the customs gate.",
		m.room().Name))
	return m
}

// At reports the room the walker is in.
func (m Model) At() town.RoomID { return m.at }

func (m Model) room() town.Room {
	r, _ := m.town.Room(m.at)
	return r
}

func (m *Model) log(warn bool, text string) {
	m.feed = append(m.feed, line{text: text, warn: warn})
	m.scroll = 0
}

// Init implements tea.Model.
func (m Model) Init() tea.Cmd { return nil }

// Update implements tea.Model.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tea.KeyPressMsg:
		return m.key(msg.String())
	}
	return m, nil
}

func (m Model) key(k string) (tea.Model, tea.Cmd) {
	exits := m.town.Exits(m.at)
	switch k {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "?":
		m.help = !m.help
	case "up", "k":
		if m.sel > 0 {
			m.sel--
		}
	case "down", "j":
		if m.sel < len(exits)-1 {
			m.sel++
		}
	case "enter":
		if m.sel < len(exits) {
			m.move(exits[m.sel].Dir)
		}
	case "n":
		m.move(town.North)
	case "e":
		m.move(town.East)
	case "s":
		m.move(town.South)
	case "w":
		m.move(town.West)
	case "pgup":
		m.scroll = min(m.scroll+5, max(len(m.feedRows(max(m.width, 30)-boxChrome))-1, 0))
	case "pgdown":
		m.scroll = max(0, m.scroll-5)
	}
	return m, nil
}

func (m *Model) move(d town.Dir) {
	from := m.room()
	e, err := m.town.Move(m.at, d)
	if err != nil {
		m.log(true, fmt.Sprintf("There is no way %s from the %s. You stay where you are.", d, from.Name))
		return
	}
	m.at, m.arrivedBy, m.walked, m.sel = e.To, e.Passage, m.walked+e.Walk, 0
	m.log(false, fmt.Sprintf("You go %s by the %s to the %s (%s).", d, e.Passage, m.room().Name, short(e.Walk)))
}

var (
	headerStyle = lipgloss.NewStyle().Reverse(true).Bold(true)
	titleStyle  = lipgloss.NewStyle().Bold(true)
	faintStyle  = lipgloss.NewStyle().Faint(true)
	warnStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("3"))
	pickStyle   = lipgloss.NewStyle().Reverse(true)
	boxStyle    = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(0, 1)
)

// boxes add 2 border columns and 2 padding columns.
const boxChrome = 4

// exitsWidth fits the longest exit row; below exitsWidth+40 columns the
// panels stack.
const exitsWidth = 50

// minFeed is the smallest events box worth showing: borders, title, 2 rows.
const minFeed = 5

// View implements tea.Model.
func (m Model) View() tea.View {
	w := max(m.width, 30)
	var top string
	if w >= exitsWidth+40 {
		left := w - exitsWidth
		room, exits := m.roomText(left-boxChrome), m.exitsText(exitsWidth-boxChrome)
		h := max(lipgloss.Height(room), lipgloss.Height(exits))
		room = boxStyle.Width(left).Render(padLines(room, h))
		exits = boxStyle.Width(exitsWidth).Render(padLines(exits, h))
		top = lipgloss.JoinHorizontal(lipgloss.Top, room, exits)
	} else {
		// narrow: exits first so the next move stays on screen
		exits := boxStyle.Width(w).Render(m.exitsText(w - boxChrome))
		room := boxStyle.Width(w).Render(m.roomText(w - boxChrome))
		top = lipgloss.JoinVertical(lipgloss.Left, exits, room)
		if m.height-1-lipgloss.Height(top) < minFeed {
			// short too: one box with the room name over its exits
			top = boxStyle.Width(w).Render(m.roomBrief(w-boxChrome) + "\n" + strings.TrimSuffix(m.exitRows(w-boxChrome), "\n"))
		}
	}
	header := m.header(w)
	rest := max(m.height-lipgloss.Height(header)-lipgloss.Height(top)-2, 3)
	var bottom string
	if m.help {
		bottom = boxStyle.Width(w).Render(helpText)
	} else {
		bottom = boxStyle.Width(w).Render(m.feedText(w-boxChrome, rest))
	}
	v := tea.NewView(lipgloss.JoinVertical(lipgloss.Left, header, top, bottom))
	v.AltScreen = true
	v.WindowTitle = "Last Ferry"
	return v
}

func (m Model) header(w int) string {
	left := fmt.Sprintf(" LAST FERRY · %s · walked %s", m.room().Name, clock(m.walked))
	right := "? help  q quit "
	gap := w - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 1 {
		return headerStyle.Render(truncate(left, w))
	}
	return headerStyle.Render(left + strings.Repeat(" ", gap) + right)
}

func (m Model) roomText(w int) string {
	r := m.room()
	var b strings.Builder
	b.WriteString(titleStyle.Render(r.Name) + "\n")
	b.WriteString(lipgloss.NewStyle().Width(w).Render(r.Description))
	if m.arrivedBy != "" {
		b.WriteString("\n" + faintStyle.Render("You came in by the "+m.arrivedBy+"."))
	}
	return b.String()
}

// roomBrief is the room heading for short screens: no description.
func (m Model) roomBrief(w int) string {
	s := titleStyle.Render(m.room().Name)
	if m.arrivedBy != "" {
		s += "\n" + faintStyle.Render(truncate("came in by the "+m.arrivedBy, w))
	}
	return s
}

func (m Model) exitsText(w int) string {
	return titleStyle.Render("Exits") + "\n" + m.exitRows(w) +
		faintStyle.Render(truncate("enter walks the picked exit, or n e s w", w))
}

func (m Model) exitRows(w int) string {
	var b strings.Builder
	for i, e := range m.town.Exits(m.at) {
		to, _ := m.town.Room(e.To)
		row := fmt.Sprintf("%s %-5s  %s → %s  %s", string(e.Dir[0]), e.Dir, e.Passage, to.Name, short(e.Walk))
		if w < exitsWidth-boxChrome {
			row = fmt.Sprintf("%s  %s → %s  %s", string(e.Dir[0]), e.Passage, to.Name, short(e.Walk))
		}
		row = truncate(row, w-2)
		if i == m.sel {
			b.WriteString(pickStyle.Render("> "+row) + "\n")
		} else {
			b.WriteString("  " + row + "\n")
		}
	}
	return b.String()
}

func (m Model) feedRows(w int) []string {
	var rows []string
	for _, l := range m.feed {
		text := lipgloss.NewStyle().Width(w).Render(l.text)
		if l.warn {
			text = warnStyle.Render(text)
		}
		rows = append(rows, strings.Split(text, "\n")...)
	}
	return rows
}

func (m Model) feedText(w, h int) string {
	rows := m.feedRows(w)
	h-- // title row
	end := len(rows) - min(m.scroll, max(len(rows)-h, 0))
	start := max(end-h, 0)
	title := "Events"
	if start > 0 {
		title += faintStyle.Render("  (pgup for older)")
	}
	if end < len(rows) {
		title += faintStyle.Render("  (pgdn for newer)")
	}
	return padLines(titleStyle.Render(title)+"\n"+strings.Join(rows[start:end], "\n"), h+1)
}

// padLines adds empty lines until s is n lines tall.
func padLines(s string, n int) string {
	if extra := n - lipgloss.Height(s); extra > 0 {
		s += strings.Repeat("\n", extra)
	}
	return s
}

const helpText = `Keys
  n e s w     walk north / east / south / west
  up / down   pick an exit (also k / j)
  enter       walk through the picked exit
  pgup pgdn   scroll the events
  ?           show or hide this help
  q, ctrl+c   quit
A move with no exit that way leaves you where you are.`

func short(d time.Duration) string { return fmt.Sprintf("%ds", int(d.Seconds())) }

func clock(d time.Duration) string {
	s := int(d.Seconds())
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}

func truncate(s string, w int) string {
	if w <= 1 || lipgloss.Width(s) <= w {
		return s
	}
	r := []rune(s)
	for len(r) > 0 && lipgloss.Width(string(r))+1 > w {
		r = r[:len(r)-1]
	}
	return string(r) + "…"
}
