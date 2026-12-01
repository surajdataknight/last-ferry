// Package tui is the keyboard-driven terminal dashboard.
package tui

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/surajdataknight/last-ferry/internal/match"
	"github.com/surajdataknight/last-ferry/internal/town"
)

// Game is the running match as the dashboard uses it; *match.Host is one.
type Game interface {
	Do(ctx context.Context, id match.PlayerID, a match.Action) (match.Result, error)
	Observe(ctx context.Context, id match.PlayerID, since int) (match.Observation, error)
}

type line struct {
	at   time.Duration
	text string
	tone match.Tone
}

// Model is the Bubble Tea model for one player's dashboard.
type Model struct {
	ctx  context.Context
	game Game
	me   match.PlayerID
	obs  match.Observation
	lost error // set once the match can no longer be reached

	sel      string // id of the picked option; "" when nothing is picked
	feed     []line
	scroll   int
	journal  bool // show the journal instead of the events
	help     bool
	quitting bool   // asking whether to leave a running match
	rivalAt  string // where a rival connects, shown until the clock starts

	width, height int
}

// New builds the dashboard for one player.
func New(ctx context.Context, g Game, me match.PlayerID) Model {
	m := Model{ctx: ctx, game: g, me: me, width: 80, height: 24}
	m.refresh()
	return m
}

// WithRivalAddress shows where the rival connects until the clock starts.
func (m Model) WithRivalAddress(url string) Model {
	m.rivalAt = url
	m.note(match.Plain, "Waiting for your rival to connect at "+url+". Press r when you are ready.")
	return m
}

// Refresh is how often the dashboard asks the match for news. The match
// never waits on the dashboard, so a slow terminal only sees news later.
const Refresh = 250 * time.Millisecond

type tickMsg struct{}

func tick() tea.Cmd { return tea.Tick(Refresh, func(time.Time) tea.Msg { return tickMsg{} }) }

// Init implements tea.Model.
func (m Model) Init() tea.Cmd { return tick() }

// Update implements tea.Model.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tickMsg:
		m.refresh()
		return m, tick()
	case tea.KeyPressMsg:
		return m.key(msg.String())
	}
	return m, nil
}

func (m *Model) refresh() {
	o, err := m.game.Observe(m.ctx, m.me, m.obs.Cursor)
	if err != nil {
		m.lost = err
		return
	}
	old := m.obs
	m.obs = o
	for _, e := range o.Events {
		m.feed = append(m.feed, line{at: e.At, text: e.Text, tone: e.Tone})
		m.scroll = 0
	}
	m.keepPick(old)
}

// keepPick holds the selection on the same option across updates. A new room
// picks its first option. If the picked person leaves, nothing is picked and
// the player is told, so enter can never go to someone else.
func (m *Model) keepPick(old match.Observation) {
	ops := m.obs.Options
	if old.Room.ID != m.obs.Room.ID {
		m.sel = ""
		if len(ops) > 0 {
			m.sel = ops[0].ID
		}
		return
	}
	if m.sel == "" || slices.ContainsFunc(ops, func(o match.Option) bool { return o.ID == m.sel }) {
		return
	}
	i := slices.IndexFunc(old.Options, func(o match.Option) bool { return o.ID == m.sel })
	m.sel = ""
	if i >= 0 && old.Options[i].Action.Kind == match.Talk && m.obs.State == match.Running {
		name := strings.TrimPrefix(old.Options[i].Label, "question ")
		m.note(match.Warn, upper(name)+" left before you could question them. Nothing is picked now.")
		return
	}
	if len(ops) > 0 {
		m.sel = ops[0].ID
	}
}

func (m *Model) note(tone match.Tone, text string) {
	m.feed = append(m.feed, line{at: m.obs.Clock, text: text, tone: tone})
	m.scroll = 0
}

func (m Model) key(k string) (tea.Model, tea.Cmd) {
	if m.quitting {
		if k == "y" || k == "ctrl+c" {
			return m, tea.Quit
		}
		m.quitting = false
		return m, nil
	}
	switch k {
	case "ctrl+c":
		return m, tea.Quit
	case "q":
		if m.obs.State == match.Running && m.lost == nil {
			m.quitting = true
			return m, nil
		}
		return m, tea.Quit
	case "?":
		m.help = !m.help
	case "tab":
		m.journal, m.scroll = !m.journal, 0
	case "up", "k":
		m.step(-1)
	case "down", "j":
		m.step(1)
	case "enter":
		if i := m.picked(); i >= 0 {
			m.do(m.obs.Options[i].Action)
		} else {
			m.note(match.Warn, "Nothing is picked: use up / down to pick an action.")
		}
	case "t":
		m.nextOf(match.Talk, "There is nobody here to question.")
	case "c":
		m.nextOf(match.Watch, "There is no entrance to watch: a solo match has nobody to catch.")
	case "n":
		m.do(match.Action{Kind: match.Move, Dir: town.North})
	case "e":
		m.do(match.Action{Kind: match.Move, Dir: town.East})
	case "s":
		m.do(match.Action{Kind: match.Move, Dir: town.South})
	case "w":
		m.do(match.Action{Kind: match.Move, Dir: town.West})
	case "f":
		m.do(match.Action{Kind: match.Search})
	case "g":
		m.do(match.Action{Kind: match.Take})
	case "b":
		m.do(match.Action{Kind: match.Board})
	case "x":
		m.do(match.Action{Kind: match.Stop})
	case "r":
		m.do(match.Action{Kind: match.Ready})
	case "pgup":
		rows, _ := m.paneRows(max(m.width, 30) - boxChrome)
		m.scroll = min(m.scroll+5, max(len(rows)-1, 0))
	case "pgdown":
		m.scroll = max(0, m.scroll-5)
	}
	return m, nil
}

func (m Model) picked() int {
	return slices.IndexFunc(m.obs.Options, func(o match.Option) bool { return o.ID == m.sel })
}

func (m *Model) step(d int) {
	ops := m.obs.Options
	if len(ops) == 0 {
		return
	}
	if i := m.picked(); i >= 0 {
		m.sel = ops[max(0, min(len(ops)-1, i+d))].ID
	} else {
		m.sel = ops[0].ID
	}
}

// nextOf picks the next option of a kind (a person to question, an
// entrance to watch); enter still has to confirm.
func (m *Model) nextOf(k match.Kind, none string) {
	var ids []string
	for _, o := range m.obs.Options {
		if o.Action.Kind == k {
			ids = append(ids, o.ID)
		}
	}
	if len(ids) == 0 {
		m.note(match.Warn, none)
		return
	}
	m.sel = ids[(slices.Index(ids, m.sel)+1)%len(ids)]
}

func (m *Model) do(a match.Action) {
	if m.obs.State == match.Waiting && a.Kind != match.Ready {
		if m.obs.Ready {
			m.note(match.Warn, "The clock has not started: it starts when your rival is ready.")
		} else {
			m.note(match.Warn, "The clock has not started: press r when you are ready.")
		}
		return
	}
	r, err := m.game.Do(m.ctx, m.me, a)
	if err != nil {
		m.lost = err
		return
	}
	m.refresh()
	if !r.OK {
		m.note(match.Warn, r.Reason)
	}
}

var (
	headerStyle = lipgloss.NewStyle().Reverse(true).Bold(true)
	bellHeader  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("0")).Background(lipgloss.Color("3"))
	titleStyle  = lipgloss.NewStyle().Bold(true)
	faintStyle  = lipgloss.NewStyle().Faint(true)
	warnStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("3"))
	bellStyle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("3"))
	foundStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("2"))
	finalStyle  = lipgloss.NewStyle().Bold(true)
	pickStyle   = lipgloss.NewStyle().Reverse(true)
	boxStyle    = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(0, 1)
)

// boxes add 2 border columns and 2 padding columns.
const boxChrome = 4

// actionsWidth fits the longest action row; below actionsWidth+40 columns
// the panels stack.
const actionsWidth = 50

// minFeed is the smallest events box worth a full layout: borders, title, 2
// rows. Below it the top shrinks to one box.
const minFeed = 5

// minEvents is how many event rows the one-box layout keeps by showing fewer
// actions (enough for a watch message at 44 columns), as long as at least
// minActions actions still show.
const (
	minEvents  = 3
	minActions = 4
)

// View implements tea.Model.
func (m Model) View() tea.View {
	w := max(m.width, 30)
	header := m.header(w)
	var top string
	if w >= actionsWidth+40 {
		left := w - actionsWidth
		room, side := m.roomText(left-boxChrome), m.sideText(actionsWidth-boxChrome)
		h := max(lipgloss.Height(room), lipgloss.Height(side))
		room = boxStyle.Width(left).Render(padLines(room, h))
		side = boxStyle.Width(actionsWidth).Render(padLines(side, h))
		top = lipgloss.JoinHorizontal(lipgloss.Top, room, side)
	} else {
		// narrow: actions first so the next move stays on screen
		side := boxStyle.Width(w).Render(m.sideText(w - boxChrome))
		room := boxStyle.Width(w).Render(m.roomText(w - boxChrome))
		top = lipgloss.JoinVertical(lipgloss.Left, side, room)
		if m.height-lipgloss.Height(header)-lipgloss.Height(top) < minFeed {
			// short too: one box, room name over as many actions as leave
			// minEvents rows of events, but never fewer than minActions
			rows := max(m.height-lipgloss.Height(header)-3-(3+minEvents), minActions)
			top = boxStyle.Width(w).Render(m.compactText(w-boxChrome, rows))
		}
	}
	rest := max(m.height-lipgloss.Height(header)-lipgloss.Height(top)-2, 2)
	bottom := boxStyle.Width(w).Render(m.paneText(w-boxChrome, rest))
	out := lipgloss.JoinVertical(lipgloss.Left, header, top, bottom)
	switch {
	case m.help:
		out = lipgloss.JoinVertical(lipgloss.Left, header, boxStyle.Width(w).Render(helpText)) // help takes the whole screen
	case m.height > 0 && m.height-lipgloss.Height(header)-lipgloss.Height(top) < 3:
		out = lipgloss.JoinVertical(lipgloss.Left, header, top) // no room for even one event
	}
	if rows := strings.Split(out, "\n"); m.height > 0 && len(rows) > m.height {
		out = strings.Join(rows[:m.height], "\n") // keep the clock and actions, lose the feed's foot
	}
	v := tea.NewView(out)
	v.AltScreen = true
	v.WindowTitle = "Last Ferry"
	return v
}

var bellNames = []string{"first bell", "second bell", "last bell"}

// recentBell names a bell rung in the last 20 seconds; the last bell stays
// up until departure.
func (m Model) recentBell() string {
	o := m.obs
	for i := len(o.Bells) - 1; i >= 0; i-- {
		if o.Clock >= o.Bells[i] {
			if i == len(o.Bells)-1 || o.Clock-o.Bells[i] < 20*time.Second {
				return bellNames[i]
			}
			return ""
		}
	}
	return ""
}

func (m Model) header(w int) string {
	o := m.obs
	style := headerStyle
	var parts []string
	switch {
	case m.quitting:
		parts = []string{"Quit the match? y quits, any other key goes back"}
		style = bellHeader
	case o.State == match.Waiting:
		parts = []string{countdown(o.Departs) + " to the ferry", "clock stopped: press r to start"}
		if o.Ready {
			parts[1] = "waiting for your rival"
		} else if m.rivalAt != "" {
			parts[1] = "press r to start"
		}
		if m.rivalAt != "" {
			parts = append(parts, "rival: "+m.rivalAt)
		}
	case o.State == match.Running:
		parts = []string{countdown(o.Departs-o.Clock) + " to the ferry"}
		if b := m.recentBell(); b != "" {
			parts = append(parts, strings.ToUpper(b))
			style = bellHeader
		}
		if d := o.Doing; d != nil {
			parts = append(parts, verb(d)+" "+secs(d.Ends-o.Clock))
		}
		parts = append(parts, o.Room.Name)
		if o.Aboard {
			parts = append(parts, "aboard")
		}
		if o.Carrying {
			parts = append(parts, "carrying the relic")
		}
	case o.Outcome != nil && o.Outcome.Won:
		parts = []string{"the ferry has sailed", "YOU WIN"}
	default:
		parts = []string{"the ferry has sailed", "YOU LOSE"}
	}
	if m.lost != nil {
		parts = append(parts, "match closed")
	}
	left := " " + strings.Join(parts, " · ")
	right := "? help  q quit "
	gap := w - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 1 {
		left = truncate(left, w)
		return style.Render(left + strings.Repeat(" ", max(w-lipgloss.Width(left), 0)))
	}
	return style.Render(left + strings.Repeat(" ", gap) + right)
}

func verb(d *match.Doing) string {
	switch d.Kind {
	case match.Move:
		return "walking"
	case match.Search:
		return "searching"
	case match.Talk:
		return "questioning"
	case match.Take:
		return "taking"
	case match.Board:
		return "boarding"
	case match.Watch:
		if d.Set {
			return "watching"
		}
		return "getting ready to watch"
	}
	return string(d.Kind)
}

func (m Model) roomText(w int) string {
	o := m.obs
	var b strings.Builder
	b.WriteString(titleStyle.Render(o.Room.Name) + "\n")
	b.WriteString(wrap(o.Room.Description, w))
	b.WriteString("\n" + wrap(m.peopleLine(), w))
	if o.ArrivedBy != "" {
		b.WriteString("\n" + faintStyle.Render(wrap("You came in by the "+o.ArrivedBy+".", w)))
	}
	switch {
	case o.Aboard && o.Carrying:
		b.WriteString("\n" + foundStyle.Render(wrap("You are aboard the ferry with the relic.", w)))
	case o.Aboard:
		b.WriteString("\n" + warnStyle.Render(wrap("You are aboard the ferry, without the relic.", w)))
	case o.Carrying:
		b.WriteString("\n" + foundStyle.Render("You carry the relic."))
	default:
		b.WriteString("\nYou carry nothing.")
	}
	return b.String()
}

func (m Model) peopleLine() string {
	var names []string
	for _, p := range m.obs.People {
		names = append(names, p.Name)
	}
	for _, s := range m.obs.Others {
		var bits []string
		if s.Carrying {
			bits = append(bits, "carrying a wrapped bundle")
		}
		if s.Doing != "" {
			bits = append(bits, s.Doing)
		}
		if len(bits) > 0 {
			names = append(names, s.Name+" ("+strings.Join(bits, ", ")+")")
		} else {
			names = append(names, s.Name)
		}
	}
	if len(names) == 0 {
		return "Nobody else is here."
	}
	return "Here: " + strings.Join(names, ", ") + "."
}

// compactText is the one top box of a short screen: room, then at most rows
// actions, scrolled to keep the pick in view.
func (m Model) compactText(w, rows int) string {
	if m.obs.Outcome != nil {
		return m.resultText(w)
	}
	head := titleStyle.Render(m.obs.Room.Name)
	if m.obs.Carrying {
		head += foundStyle.Render(" · relic")
	}
	for _, s := range m.obs.Others {
		if s.Carrying {
			head += warnStyle.Render(" · rival with bundle")
		} else {
			head += " · rival here"
		}
	}
	ops := m.obs.Options
	shown, more := len(ops), ""
	if shown > rows {
		if mark := fmt.Sprintf(" · %d more ↕", len(ops)-rows); lipgloss.Width(head)+lipgloss.Width(mark) <= w {
			head += faintStyle.Render(mark)
			shown = rows
		} else {
			shown = max(rows-1, 1)
			more = "\n" + faintStyle.Render(truncate(fmt.Sprintf("  %d more: up / down", len(ops)-shown), w))
		}
	}
	start := 0
	if i := m.picked(); i >= shown {
		start = i - shown + 1
	}
	return head + "\n" + strings.TrimSuffix(m.optionRows(w, start, start+shown), "\n") + more + m.aboardLine(w)
}

func (m Model) sideText(w int) string {
	if m.obs.Outcome != nil {
		return m.resultText(w)
	}
	var b strings.Builder
	b.WriteString(titleStyle.Render("Actions") + "\n")
	if d := m.obs.Doing; d != nil {
		b.WriteString(bellStyle.Render(wrap(fmt.Sprintf("Now %s, %s left. x stops.", d.What, secs(d.Ends-m.obs.Clock)), w)) + "\n")
	}
	b.WriteString(m.optionRows(w, 0, len(m.obs.Options)))
	b.WriteString(strings.TrimPrefix(m.aboardLine(w), "\n"))
	hint := "enter does the picked action"
	switch {
	case m.obs.State == match.Waiting && m.obs.Ready:
		hint = "you are ready; waiting for your rival"
	case m.obs.State == match.Waiting:
		hint = "press r to start the clock"
	}
	if len(m.obs.Options) > 0 {
		b.WriteString(faintStyle.Render(truncate(hint, w)))
	}
	return strings.TrimSuffix(b.String(), "\n")
}

func (m Model) aboardLine(w int) string {
	if !m.obs.Aboard {
		return ""
	}
	return "\n" + wrap(fmt.Sprintf("Aboard. She sails at %s; nothing to do but wait.", clock(m.obs.Departs)), w)
}

// optionRows renders the options from index from up to to.
func (m Model) optionRows(w, from, to int) string {
	var b strings.Builder
	for _, o := range m.obs.Options[from:to] {
		row := optionRow(o, w-2)
		if o.ID == m.sel {
			b.WriteString(pickStyle.Render("> "+row) + "\n")
		} else {
			b.WriteString("  " + row + "\n")
		}
	}
	return b.String()
}

// optionRow is "key  label" with the time it takes at the right edge.
func optionRow(o match.Option, w int) string {
	label := o.Label
	if o.Action.Kind == match.Move && w >= actionsWidth-boxChrome-2 {
		label = fmt.Sprintf("%-5s  %s", o.Action.Dir, o.Label)
	}
	row := keyFor(o) + "  " + label
	takes := short(o.Takes)
	if o.Action.Kind == match.Watch {
		takes += ", ends " + clock(o.Until)
		if lipgloss.Width(row)+2+lipgloss.Width(takes) > w {
			row = keyFor(o) + "  watch " + o.Action.Via // keep the end time on a narrow screen
		}
	}
	if gap := w - lipgloss.Width(row) - lipgloss.Width(takes); gap >= 2 {
		return row + strings.Repeat(" ", gap) + takes
	}
	return truncate(row+"  "+takes, w)
}

func keyFor(o match.Option) string {
	switch o.Action.Kind {
	case match.Move:
		return string(o.Action.Dir[0])
	case match.Talk:
		return "t"
	case match.Search:
		return "f"
	case match.Take:
		return "g"
	case match.Board:
		return "b"
	case match.Watch:
		return "c"
	}
	return " "
}

func (m Model) resultText(w int) string {
	o := m.obs.Outcome
	var b strings.Builder
	b.WriteString(titleStyle.Render("Result") + "\n")
	if o.Won {
		b.WriteString(foundStyle.Render("YOU WIN") + "\n")
	} else {
		b.WriteString(warnStyle.Bold(true).Render("YOU LOSE") + "\n")
	}
	b.WriteString(wrap(o.Headline, w) + "\n")
	for _, f := range o.Facts {
		b.WriteString(strings.Join(hang("· ", f, w), "\n") + "\n")
	}
	b.WriteString(faintStyle.Render("q quits"))
	return b.String()
}

// paneRows renders the events or the journal, and where the newest entry
// starts.
func (m Model) paneRows(w int) (rows []string, newest int) {
	if m.journal {
		for _, e := range m.obs.Journal {
			newest = len(rows)
			rows = append(rows, hang(clock(e.At)+"  ", e.From+": "+e.Text, w)...)
		}
		return rows, newest
	}
	for _, l := range m.feed {
		newest = len(rows)
		style := lipgloss.NewStyle()
		switch l.tone {
		case match.Warn:
			style = warnStyle
		case match.Bell:
			style = bellStyle
		case match.Found:
			style = foundStyle
		case match.Final:
			style = finalStyle
		}
		for i, r := range hang(clock(l.at)+"  ", l.text, w) {
			if i == 0 {
				stamp, text, _ := strings.Cut(r, "  ")
				rows = append(rows, faintStyle.Render(stamp)+"  "+style.Render(text))
			} else {
				rows = append(rows, style.Render(r))
			}
		}
	}
	return rows, newest
}

func (m Model) paneText(w, h int) string {
	rows, newest := m.paneRows(w)
	h-- // title row
	end := len(rows) - min(m.scroll, max(len(rows)-h, 0))
	start := max(end-h, 0)
	if m.scroll == 0 && newest < start {
		// the newest entry is taller than the box: show how it starts
		start, end = newest, newest+h
	}
	title, hint := "Events", "tab: journal"
	if m.journal {
		title, hint = "Journal", "tab: events"
	}
	if start > 0 {
		hint += "  pgup older"
	}
	if end < len(rows) && m.scroll > 0 {
		hint += "  pgdn newer"
	}
	head := titleStyle.Render(title) + faintStyle.Render(truncate("  "+hint, max(w-len(title), 1)))
	return padLines(head+"\n"+strings.Join(rows[start:end], "\n"), h+1)
}

// hang wraps text to w columns after a prefix, indenting the following
// lines under the text.
func hang(prefix, text string, w int) []string {
	pw := lipgloss.Width(prefix)
	lines := strings.Split(wrap(text, max(w-pw, 10)), "\n")
	for i := range lines {
		if i == 0 {
			lines[i] = prefix + lines[i]
		} else {
			lines[i] = strings.Repeat(" ", pw) + lines[i]
		}
	}
	return lines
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
  up / down   pick an action (also k / j); enter does it
  t           pick the next person to question
  c           pick the next entrance to watch
  f search    g take the relic    b board the ferry
  x           stop what you are doing
  r           start the clock
  tab         events or journal; pgup pgdn scroll
  ?           this help; q quits (asks during a match)
Rules
  Reading the screen is free. Every action takes time,
  happens when it finishes, and you do one at a time.
  An action that would finish after the ferry sails is
  refused; one that finishes as she sails still counts.
  Boarding is final. Be aboard with the relic to win.
  A watch takes 10s to set, then lasts 60s. It catches
  a rival who comes in by that entrance with the relic.`

func wrap(s string, w int) string { return lipgloss.NewStyle().Width(max(w, 1)).Render(s) }

func short(d time.Duration) string { return fmt.Sprintf("%ds", int(d.Seconds())) }

func secs(d time.Duration) string { return fmt.Sprintf("%ds", int((d+time.Second-1)/time.Second)) }

func clock(d time.Duration) string {
	s := int(d / time.Second)
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}

// countdown rounds up, so the full length shows at the start.
func countdown(d time.Duration) string { return clock(d + time.Second - 1) }

func upper(s string) string {
	r, n := utf8.DecodeRuneInString(s)
	return string(unicode.ToUpper(r)) + s[n:]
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
