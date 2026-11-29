// Package match runs one match in the port town: the clock, the ferry bells
// and departure, the townsfolk, the relic and the players' actions.
//
// Timing rules: reading an Observation is free. Every other action takes
// match time and takes effect only when it finishes; a player has at most one
// in progress. An action that would finish after the ferry sails is refused
// when it is asked for; one that finishes at the very moment she sails still
// counts, because at any one instant actions finish before people walk, bells
// ring or the ferry leaves.
//
// A Match is not safe for concurrent use; a Host owns it on one goroutine.
package match

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/surajdataknight/last-ferry/internal/town"
)

// PlayerID names a player.
type PlayerID string

// You is the human player.
const You PlayerID = "you"

// State is where a match is in its life.
type State string

const (
	Waiting State = "waiting" // the clock has not started
	Running State = "running"
	Over    State = "over" // the ferry has sailed; the result is frozen
)

// Kind is what a player asks to do.
type Kind string

const (
	Ready  Kind = "ready"  // be ready to start the clock (immediate)
	Move   Kind = "move"   // walk a passage
	Search Kind = "search" // search the room
	Talk   Kind = "talk"   // question a person in the room
	Take   Kind = "take"   // take the relic once found
	Board  Kind = "board"  // board the ferry at the dock
	Stop   Kind = "stop"   // drop the action in progress (immediate)
)

// Action is one request. A move names a passage or, without one, a
// direction; a talk names a person by id.
type Action struct {
	Kind   Kind
	Dir    town.Dir
	Via    string
	Person string
}

// Result says whether a request was accepted and, if not, why.
type Result struct {
	OK     bool
	Reason string
}

var accept = Result{OK: true}

func refuse(reason string) Result { return Result{Reason: reason} }

// Config sets how long a match runs and how long each action takes.
type Config struct {
	Length time.Duration // from the start of the clock to departure
	Seed   int64         // picks the relic's hiding place
	Search time.Duration
	Talk   time.Duration
	Take   time.Duration
	Board  time.Duration
}

// Standard is the default match: the ferry sails 15 minutes after the start.
func Standard(seed int64) Config {
	return Config{
		Length: 15 * time.Minute,
		Seed:   seed,
		Search: 30 * time.Second,
		Talk:   15 * time.Second,
		Take:   5 * time.Second,
		Board:  10 * time.Second,
	}
}

// Quick is the quick-play match: 6 minutes.
func Quick(seed int64) Config {
	c := Standard(seed)
	c.Length = 6 * time.Minute
	return c
}

// Bells are the clock times of the first, second and last bell: a third of
// the way, two thirds of the way, and one minute before departure.
func (c Config) Bells() []time.Duration {
	return []time.Duration{c.Length / 3, 2 * c.Length / 3, c.Length - time.Minute}
}

func (c Config) check() error {
	if c.Length < 4*time.Minute || c.Length > time.Hour {
		return fmt.Errorf("match length %v: want 4 to 60 minutes", c.Length)
	}
	if c.Search <= 0 || c.Talk <= 0 || c.Take <= 0 || c.Board <= 0 {
		return errors.New("every action needs a time")
	}
	return nil
}

// Tone tells an interface how to show an event.
type Tone string

const (
	Plain Tone = "plain"
	Bell  Tone = "bell"   // a ferry bell: everyone hears it
	Warn  Tone = "warn"   // something did not go your way
	Found Tone = "found"  // the relic changed hands or was found
	Final Tone = "result" // the ferry sailed
)

// Event is one thing a player saw, heard or did. Seq counts from 1 for each
// player.
type Event struct {
	Seq  int
	At   time.Duration
	Tone Tone
	Text string
}

// Entry is one line in a player's clue journal.
type Entry struct {
	At   time.Duration
	From string
	Text string
}

// Exit is a way out of the player's room.
type Exit struct {
	Dir     town.Dir
	Passage string
	To      string // room name
	Walk    time.Duration
}

// Person is someone the player can see.
type Person struct {
	ID   string
	Name string
}

// Doing is the action a player has in progress.
type Doing struct {
	Kind Kind
	What string
	Ends time.Duration
}

// Option is an action the player can ask for here. ID stays the same while
// the option exists, so an interface can keep a selection on it.
type Option struct {
	ID     string
	Label  string
	Takes  time.Duration
	Action Action
}

// Outcome is a player's frozen result.
type Outcome struct {
	Won      bool
	Headline string
	Facts    []string
}

// Observation is everything one player can see right now. It shares nothing
// with the match.
type Observation struct {
	Player    PlayerID
	State     State
	Clock     time.Duration // match time since the clock started
	Departs   time.Duration // match time the ferry sails
	Bells     []time.Duration
	Room      town.Room
	ArrivedBy string
	Exits     []Exit
	People    []Person
	Carrying  bool
	Aboard    bool
	Doing     *Doing
	Options   []Option
	Journal   []Entry
	Events    []Event // the player's events after the cursor asked for
	Cursor    int     // Seq of the player's newest event
	Outcome   *Outcome
}

type player struct {
	id        PlayerID
	at        town.RoomID
	arrivedBy string
	ready     bool
	found     bool // has seen the relic in its hiding place
	carrying  bool
	tookAt    time.Duration
	aboard    bool
	boardedAt time.Duration
	job       *job
	journal   []Entry
	events    []Event
	outcome   *Outcome
}

type job struct {
	kind Kind
	what string
	ends time.Duration
	item *item
	with *local // the person being questioned
}

// item is one scheduled happening on the match clock.
type item struct {
	at   time.Duration
	rank int
	seq  int
	run  func()
	dead bool
}

// At the same instant: actions finish, then people walk, then bells ring,
// then the ferry sails.
const (
	rankAction = iota
	rankPeople
	rankBell
	rankDeparture
)

func byTime(a, b *item) int {
	return cmp.Or(cmp.Compare(a.at, b.at), cmp.Compare(a.rank, b.rank), cmp.Compare(a.seq, b.seq))
}

// Match is one game in the port town.
type Match struct {
	town    *town.Town
	cfg     Config
	clock   Clock
	hide    Hideout
	state   State
	start   time.Time
	now     time.Duration
	queue   []*item
	seq     int
	players map[PlayerID]*player
	order   []PlayerID
	people  []*local
	relicBy PlayerID // who carries the relic; empty while it is hidden
}

// ErrNoPlayer is returned for a player id that is not in the match.
var ErrNoPlayer = errors.New("no such player")

// New sets up a match. Every player starts in the Fish Market; the clock
// starts when every player is ready.
func New(cfg Config, clock Clock, players ...PlayerID) (*Match, error) {
	if err := cfg.check(); err != nil {
		return nil, err
	}
	if len(players) == 0 {
		players = []PlayerID{You}
	}
	m := &Match{
		town:    town.Port(),
		cfg:     cfg,
		clock:   clock,
		hide:    pickHideout(cfg.Seed),
		state:   Waiting,
		players: map[PlayerID]*player{},
		people:  newPeople(),
	}
	for _, id := range players {
		if m.players[id] != nil {
			return nil, fmt.Errorf("player %q given twice", id)
		}
		p := &player{id: id, at: town.Market}
		m.players[id] = p
		m.order = append(m.order, id)
		m.tell(p, Plain, "Last night a courier hid a stolen relic somewhere in town. Be aboard the ferry with it when she sails.")
		m.tell(p, Plain, "Word on the quay: "+lower(fourPlaces.Text)+" Noted in your journal.")
		m.learn(p, "word on the quay", fourPlaces.Text)
		m.tell(p, Plain, fmt.Sprintf("You are in the %s. The ferry sails %d minutes after the clock starts; it starts when you are ready.",
			m.roomName(p.at), int(cfg.Length/time.Minute))+m.here(p))
	}
	return m, nil
}

// Do asks for an action on behalf of a player.
func (m *Match) Do(id PlayerID, a Action) Result {
	m.catchUp()
	p := m.players[id]
	switch {
	case p == nil:
		return refuse("No such player.")
	case m.state == Over:
		return refuse("The ferry has sailed; the match is over.")
	case a.Kind == Ready:
		return m.ready(p)
	case m.state == Waiting:
		return refuse("The clock has not started yet.")
	case p.aboard:
		return refuse("You are aboard the ferry; all that is left is to wait for her to sail.")
	case a.Kind == Stop:
		return m.stop(p)
	case p.job != nil:
		return refuse(fmt.Sprintf("You are busy %s (%s left); stop that first.", p.job.what, secs(p.job.ends-m.now)))
	}
	switch a.Kind {
	case Move:
		return m.move(p, a)
	case Search:
		return m.search(p)
	case Talk:
		return m.talk(p, a)
	case Take:
		return m.take(p)
	case Board:
		return m.board(p)
	}
	return refuse(fmt.Sprintf("Unknown action %q.", a.Kind))
}

// Observe reports what a player can see, with their events after the cursor
// since.
func (m *Match) Observe(id PlayerID, since int) (Observation, error) {
	m.catchUp()
	p := m.players[id]
	if p == nil {
		return Observation{}, ErrNoPlayer
	}
	room, _ := m.town.Room(p.at)
	o := Observation{
		Player:    id,
		State:     m.state,
		Clock:     m.now,
		Departs:   m.cfg.Length,
		Bells:     m.cfg.Bells(),
		Room:      room,
		ArrivedBy: p.arrivedBy,
		Carrying:  p.carrying,
		Aboard:    p.aboard,
		Journal:   slices.Clone(p.journal),
		Cursor:    len(p.events),
	}
	for _, e := range m.town.Exits(p.at) {
		o.Exits = append(o.Exits, Exit{Dir: e.Dir, Passage: e.Passage, To: m.roomName(e.To), Walk: e.Walk})
	}
	for _, n := range m.people {
		if n.at == p.at {
			o.People = append(o.People, Person{ID: n.id, Name: n.name})
		}
	}
	if p.job != nil {
		o.Doing = &Doing{Kind: p.job.kind, What: p.job.what, Ends: p.job.ends}
	}
	o.Options = m.options(p, o)
	if since = max(since, 0); since < len(p.events) {
		o.Events = slices.Clone(p.events[since:])
	}
	if p.outcome != nil {
		out := *p.outcome
		out.Facts = slices.Clone(out.Facts)
		o.Outcome = &out
	}
	return o, nil
}

// catchUp runs everything scheduled up to the clock's time, in order and at
// the times it was scheduled for, however late it is asked. A departure that
// is due is therefore decided against the deadline, never against the moment
// someone happened to look.
func (m *Match) catchUp() {
	if m.state != Running {
		return
	}
	now := m.clock.Now().Sub(m.start)
	for m.state == Running && len(m.queue) > 0 && m.queue[0].at <= now {
		it := m.queue[0]
		m.queue = m.queue[1:]
		if it.dead {
			continue
		}
		m.now = it.at
		it.run()
	}
	if m.state == Running && now > m.now {
		m.now = now
	}
}

func (m *Match) schedule(at time.Duration, rank int, run func()) *item {
	m.seq++
	it := &item{at: at, rank: rank, seq: m.seq, run: run}
	i, _ := slices.BinarySearchFunc(m.queue, it, byTime)
	m.queue = slices.Insert(m.queue, i, it)
	return it
}

func (m *Match) ready(p *player) Result {
	if m.state != Waiting {
		return refuse("The clock is already running.")
	}
	if p.ready {
		return refuse("You are already ready.")
	}
	p.ready = true
	for _, id := range m.order {
		if !m.players[id].ready {
			m.tell(p, Plain, "You are ready. The clock starts when everyone is.")
			return accept
		}
	}
	m.startClock()
	return accept
}

var (
	bellNames = []string{"first", "second", "last"}
	bellRings = []string{"once", "twice", "three times"}
)

func (m *Match) startClock() {
	m.state, m.start, m.now = Running, m.clock.Now(), 0
	bells := m.cfg.Bells()
	for i, at := range bells {
		m.schedule(at, rankBell, func() {
			m.tellAll(Bell, fmt.Sprintf("The ferry bell rings %s: the %s bell. The ferry sails in %s.",
				bellRings[i], bellNames[i], clock(m.cfg.Length-m.now)))
		})
	}
	for _, n := range m.people {
		for _, s := range n.route {
			m.schedule(bells[s.bell-1]+s.after, rankPeople, func() { m.walk(n, s.via) })
		}
	}
	m.schedule(m.cfg.Length, rankDeparture, m.depart)
	m.tellAll(Plain, fmt.Sprintf("The clock is running. The ferry sails at %s; the bells ring at %s, %s and %s.",
		clock(m.cfg.Length), clock(bells[0]), clock(bells[1]), clock(bells[2])))
}

// begin puts an action in progress, unless it could not finish before the
// ferry sails.
func (m *Match) begin(p *player, kind Kind, what string, takes time.Duration, done func()) (*job, Result) {
	if left := m.cfg.Length - m.now; takes > left {
		return nil, refuse(fmt.Sprintf("Too late: %s takes %s and the ferry sails in %s.", what, secs(takes), clock(left)))
	}
	j := &job{kind: kind, what: what, ends: m.now + takes}
	j.item = m.schedule(j.ends, rankAction, func() {
		p.job = nil
		done()
	})
	p.job = j
	m.tell(p, Plain, fmt.Sprintf("You start %s (%s).", what, secs(takes)))
	return j, accept
}

func (m *Match) drop(p *player) {
	p.job.item.dead = true
	p.job = nil
}

func (m *Match) stop(p *player) Result {
	if p.job == nil {
		return refuse("You are not doing anything.")
	}
	what := p.job.what
	m.drop(p)
	m.tell(p, Plain, "You stop "+what+".")
	return accept
}

func (m *Match) move(p *player, a Action) Result {
	here := m.roomName(p.at)
	var exit town.Exit
	switch {
	case a.Via != "":
		found := false
		for _, e := range m.town.Exits(p.at) {
			if e.Passage == a.Via {
				exit, found = e, true
			}
		}
		if !found {
			return refuse(fmt.Sprintf("There is no %s out of the %s. You stay where you are.", a.Via, here))
		}
	case a.Dir == "":
		return refuse("Say which way to walk.")
	default:
		var err error
		if exit, err = m.town.Move(p.at, a.Dir); err != nil {
			return refuse(fmt.Sprintf("There is no way %s from the %s. You stay where you are.", a.Dir, here))
		}
	}
	to := m.roomName(exit.To)
	_, r := m.begin(p, Move, fmt.Sprintf("walking the %s to the %s", exit.Passage, to), exit.Walk, func() {
		p.at, p.arrivedBy = exit.To, exit.Passage
		m.tell(p, Plain, fmt.Sprintf("You come in by the %s to the %s.", exit.Passage, to)+m.here(p))
	})
	return r
}

func (m *Match) search(p *player) Result {
	room := m.roomName(p.at)
	_, r := m.begin(p, Search, "searching the "+room, m.cfg.Search, func() {
		switch {
		case p.at == m.hide.Room && m.relicBy == "":
			p.found = true
			m.tell(p, Found, fmt.Sprintf("You find the relic %s. It is yours if you take it.", m.hide.Spot))
			m.learn(p, "your search", fmt.Sprintf("The relic is in the %s, %s.", room, m.hide.Spot))
		case p.at == m.hide.Room && m.relicBy == p.id:
			m.tell(p, Plain, "The hiding place is empty: the relic is under your coat.")
		case p.at == m.hide.Room:
			m.tell(p, Warn, fmt.Sprintf("You find the hiding place %s, but it is empty. Someone got here first.", m.hide.Spot))
		case p.at == town.Dock:
			line, s := dockNote.tell(m.hide)
			m.tell(p, Plain, fmt.Sprintf("Under a bollard you find a torn note in the courier's hand: “%s” Noted in your journal.", line))
			m.learn(p, "a note at the dock", s.Text)
		default:
			m.tell(p, Plain, fmt.Sprintf("You search the %s and find nothing hidden here.", room))
		}
	})
	return r
}

func (m *Match) talk(p *player, a Action) Result {
	if a.Person == "" {
		return refuse("Say whom to question.")
	}
	var n *local
	for _, x := range m.people {
		if x.id == a.Person {
			n = x
		}
	}
	switch {
	case n == nil:
		return refuse(fmt.Sprintf("Nobody called %q is in town.", a.Person))
	case n.at != p.at:
		return refuse(fmt.Sprintf("%s is not here.", upper(n.name)))
	}
	j, r := m.begin(p, Talk, "questioning "+n.name, m.cfg.Talk, func() {
		line, s := n.knows.tell(m.hide)
		m.tell(p, Plain, fmt.Sprintf("%s: “%s” Noted in your journal.", upper(n.name), line))
		m.learn(p, n.name, s.Text)
	})
	if j != nil {
		j.with = n
	}
	return r
}

func (m *Match) take(p *player) Result {
	switch {
	case p.carrying:
		return refuse("You already carry the relic.")
	case !p.found || p.at != m.hide.Room || m.relicBy != "":
		return refuse("You have not found anything here to take; search first.")
	}
	_, r := m.begin(p, Take, "taking the relic", m.cfg.Take, func() {
		if m.relicBy != "" {
			m.tell(p, Warn, "The relic is gone before you can take it.")
			return
		}
		m.relicBy, p.carrying, p.tookAt = p.id, true, m.now
		m.tell(p, Found, "You take the relic and tuck it under your coat.")
	})
	return r
}

func (m *Match) board(p *player) Result {
	if p.at != town.Dock {
		return refuse(fmt.Sprintf("The ferry is at the Ferry Dock; you are in the %s.", m.roomName(p.at)))
	}
	_, r := m.begin(p, Board, "boarding the ferry", m.cfg.Board, func() {
		p.aboard, p.boardedAt = true, m.now
		if p.carrying {
			m.tell(p, Found, fmt.Sprintf("You board the ferry with the relic under your coat. She sails at %s.", clock(m.cfg.Length)))
		} else {
			m.tell(p, Warn, fmt.Sprintf("You board the ferry without the relic. There is no getting off; she sails at %s.", clock(m.cfg.Length)))
		}
	})
	return r
}

// walk moves a townsperson through a passage. Whoever was questioning them
// is cut off.
func (m *Match) walk(n *local, via string) {
	var exit town.Exit
	found := false
	for _, e := range m.town.Exits(n.at) {
		if e.Passage == via {
			exit, found = e, true
		}
	}
	if !found {
		return // routes are checked by a test
	}
	from := n.at
	n.at = exit.To
	for _, id := range m.order {
		p := m.players[id]
		switch {
		case p.job != nil && p.job.with == n:
			m.drop(p)
			m.tell(p, Warn, fmt.Sprintf("%s walks off by the %s before answering you.", upper(n.name), via))
		case p.at == from:
			m.tell(p, Plain, fmt.Sprintf("%s leaves by the %s.", upper(n.name), via))
		case p.at == exit.To:
			m.tell(p, Plain, fmt.Sprintf("%s comes in by the %s.", upper(n.name), via))
		}
	}
}

func (m *Match) depart() {
	m.state = Over
	m.queue = nil
	for _, id := range m.order {
		p := m.players[id]
		p.job = nil
		p.outcome = m.outcomeFor(p)
		m.tell(p, Final, fmt.Sprintf("The ferry sails at %s. %s", clock(m.now), p.outcome.Headline))
	}
}

func (m *Match) outcomeFor(p *player) *Outcome {
	o := &Outcome{Won: p.aboard && p.carrying}
	where := m.roomName(p.at)
	switch {
	case o.Won:
		o.Headline = "You win: you were aboard with the relic when she sailed."
	case p.aboard:
		o.Headline = "You lose: you were aboard, but without the relic."
	case p.carrying:
		o.Headline = fmt.Sprintf("You lose: she sailed while you stood in the %s with the relic.", where)
	default:
		o.Headline = "You lose: she sailed without you and without the relic."
	}
	o.Facts = append(o.Facts, fmt.Sprintf("The ferry sailed at %s.", clock(m.cfg.Length)))
	if p.aboard {
		o.Facts = append(o.Facts, fmt.Sprintf("You boarded at %s.", clock(p.boardedAt)))
	} else {
		o.Facts = append(o.Facts, fmt.Sprintf("You were in the %s, not aboard.", where))
	}
	if p.carrying {
		o.Facts = append(o.Facts, fmt.Sprintf("You took the relic at %s.", clock(p.tookAt)))
	}
	o.Facts = append(o.Facts, fmt.Sprintf("The relic was hidden in the %s, %s (seed %d).",
		m.roomName(m.hide.Room), m.hide.Spot, m.cfg.Seed))
	return o
}

func (m *Match) options(p *player, o Observation) []Option {
	if m.state == Over || p.aboard {
		return nil
	}
	var out []Option
	for _, e := range o.Exits {
		out = append(out, Option{ID: "move:" + e.Passage, Label: e.Passage + " → " + e.To, Takes: e.Walk,
			Action: Action{Kind: Move, Dir: e.Dir, Via: e.Passage}})
	}
	for _, s := range o.People {
		out = append(out, Option{ID: "talk:" + s.ID, Label: "question " + s.Name, Takes: m.cfg.Talk,
			Action: Action{Kind: Talk, Person: s.ID}})
	}
	out = append(out, Option{ID: "search", Label: "search the " + o.Room.Name, Takes: m.cfg.Search,
		Action: Action{Kind: Search}})
	if p.found && p.at == m.hide.Room && m.relicBy == "" {
		out = append(out, Option{ID: "take", Label: "take the relic", Takes: m.cfg.Take, Action: Action{Kind: Take}})
	}
	if p.at == town.Dock {
		out = append(out, Option{ID: "board", Label: "board the ferry", Takes: m.cfg.Board, Action: Action{Kind: Board}})
	}
	return out
}

func (m *Match) tell(p *player, tone Tone, text string) {
	p.events = append(p.events, Event{Seq: len(p.events) + 1, At: m.now, Tone: tone, Text: text})
}

func (m *Match) tellAll(tone Tone, text string) {
	for _, id := range m.order {
		m.tell(m.players[id], tone, text)
	}
}

// learn adds a clue to a player's journal once.
func (m *Match) learn(p *player, from, text string) {
	for _, e := range p.journal {
		if e.Text == text {
			return
		}
	}
	p.journal = append(p.journal, Entry{At: m.now, From: from, Text: text})
}

func (m *Match) roomName(id town.RoomID) string {
	r, _ := m.town.Room(id)
	return r.Name
}

// here names the townsfolk in the player's room, as a sentence with a
// leading space, or "".
func (m *Match) here(p *player) string {
	var names []string
	for _, n := range m.people {
		if n.at == p.at {
			names = append(names, n.name)
		}
	}
	switch len(names) {
	case 0:
		return ""
	case 1:
		return " " + upper(names[0]) + " is here."
	}
	return " " + upper(strings.Join(names[:len(names)-1], ", ")+" and "+names[len(names)-1]) + " are here."
}

// clock shows match time as m:ss.
func clock(d time.Duration) string {
	s := int(d / time.Second)
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}

// secs shows a short span in whole seconds, rounded up.
func secs(d time.Duration) string {
	return fmt.Sprintf("%ds", int((d+time.Second-1)/time.Second))
}

func upper(s string) string {
	r, n := utf8.DecodeRuneInString(s)
	return string(unicode.ToUpper(r)) + s[n:]
}

func lower(s string) string {
	r, n := utf8.DecodeRuneInString(s)
	return string(unicode.ToLower(r)) + s[n:]
}
