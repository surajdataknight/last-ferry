// Package match runs one match in the port town: the clock, the ferry bells
// and departure, the townsfolk, the relic, the players' actions and the
// watches they keep on entrances.
//
// Timing rules: reading an Observation is free. Every other action takes
// match time and takes effect only when it finishes; a player has at most one
// in progress. An action that would finish after the ferry sails is refused
// when it is asked for; one that finishes at the very moment she sails still
// counts, because at any one instant actions finish before people walk, bells
// ring or the ferry leaves.
//
// A watch is set when its preparation finishes and lasts until its window
// ends. It catches whoever comes in by the watched entrance carrying the
// relic at any moment in between, both ends included, and then the relic
// changes hands once.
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

const (
	You   PlayerID = "you"   // the human player
	Rival PlayerID = "rival" // the second player, when there is one
)

// rivalName is how a player is shown to the other one.
const rivalName = "your rival"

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
	Watch  Kind = "watch"  // watch one entrance of the room for the relic carrier
	Board  Kind = "board"  // board the ferry at the dock
	Stop   Kind = "stop"   // drop the action in progress (immediate)
)

// Action is one request. A move names a passage or, without one, a
// direction; a watch names an entrance of the room; a talk names a person by
// id.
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
	Length    time.Duration // from the start of the clock to departure
	Seed      int64         // picks the relic's hiding place
	Search    time.Duration
	Talk      time.Duration
	Take      time.Duration
	Board     time.Duration
	WatchPrep time.Duration // getting ready to watch an entrance
	WatchFor  time.Duration // how long a watch lasts once it is set
}

// Standard is the default match: the ferry sails 15 minutes after the start.
func Standard(seed int64) Config {
	return Config{
		Length:    15 * time.Minute,
		Seed:      seed,
		Search:    30 * time.Second,
		Talk:      15 * time.Second,
		Take:      5 * time.Second,
		Board:     10 * time.Second,
		WatchPrep: 10 * time.Second,
		WatchFor:  60 * time.Second,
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
	if c.Search <= 0 || c.Talk <= 0 || c.Take <= 0 || c.Board <= 0 || c.WatchPrep <= 0 || c.WatchFor <= 0 {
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

	// for screens that draw the town: who the event shows coming, going or
	// speaking (a townsperson's id, or "rival"), the passage they came in
	// (In) or left by, and what they said to you
	Who  string
	Via  string
	In   bool
	Said string
}

// rivalWho is the other player in an event's Who.
const rivalWho = "rival"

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

// Seen is another player in the same room, as far as you can see them. A
// watch shows which entrance it covers only to someone who saw it prepared.
type Seen struct {
	ID       PlayerID
	Name     string
	Carrying bool   // a wrapped bundle under their arm: the relic
	Doing    string // what they are visibly doing; "" when idle
	Watching string // the entrance they watch, if you saw the watch prepared

	// a walk they set off on in front of you: the passage, its start and end
	Via         string
	Since, Ends time.Duration
}

// Doing is the action a player has in progress.
type Doing struct {
	Kind  Kind
	What  string
	Since time.Duration // when it started; for a watch, when the current phase did
	Ends  time.Duration // for a watch: when the preparation ends, then when the watch does
	Set   bool          // a watch that is set and catching
	Via   string        // the passage of a walk or a watch
}

// Option is an action the player can ask for here. ID stays the same while
// the option exists, so an interface can keep a selection on it.
type Option struct {
	ID     string
	Label  string
	Takes  time.Duration
	Until  time.Duration // a watch: the match time it would end if started now
	Action Action
}

// Map is the part of the town a player has found: the rooms they have stood
// in, the passages out of those rooms, and the rooms at the far end of them.
// It only grows, and each player has their own.
type Map struct {
	Width, Height int // how far the whole town's drawing reaches
	Rooms         []MapRoom
	Passages      []town.Passage
}

// MapRoom is a room on a player's map.
type MapRoom struct {
	ID   town.RoomID
	Name string
	X, Y int
	Been bool // stood in; otherwise only seen at the far end of a passage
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
	Ready     bool          // the player has said they are ready
	Clock     time.Duration // match time since the clock started
	Departs   time.Duration // match time the ferry sails
	Bells     []time.Duration
	Room      town.Room
	ArrivedBy string
	Exits     []Exit
	People    []Person
	Others    []Seen // other players in the room
	Carrying  bool
	Aboard    bool
	Doing     *Doing
	Options   []Option
	Journal   []Entry
	Events    []Event // the player's events after the cursor asked for
	Cursor    int     // Seq of the player's newest event
	Outcome   *Outcome
	Map       Map
}

type player struct {
	id        PlayerID
	at        town.RoomID
	been      map[town.RoomID]bool // every room they have stood in
	arrivedBy string
	ready     bool
	found     bool // has seen the relic in its hiding place
	carrying  bool
	aboard    bool
	boardedAt time.Duration
	job       *job
	journal   []Entry
	events    []Event
	outcome   *Outcome
}

type job struct {
	kind  Kind
	what  string        // as the player sees it
	shown string        // as others in the room see it
	start time.Duration // when it started; for a watch, when the current phase did
	ends  time.Duration // when it finishes; for a watch, when the current phase does
	item  *item
	with  *local // the person being questioned

	// a watch
	via   string
	setAt time.Duration
	until time.Duration
	set   bool
	saw   map[PlayerID]bool // who saw it being prepared
}

// handoff is one time the relic changed hands.
type handoff struct {
	at       time.Duration
	from, to PlayerID // from is empty when it came out of its hiding place
	via      string   // the watched entrance, for a catch
}

// item is one scheduled happening on the match clock.
type item struct {
	at   time.Duration
	rank int
	seq  int
	run  func()
	dead bool
}

// At the same instant: actions finish, then watches end, then people walk,
// then bells ring, then the ferry sails. Watches end after actions so a
// watch still covers an arrival at its very last moment.
const (
	rankAction = iota
	rankWatchEnd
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
	relicBy PlayerID  // who carries the relic; empty while it is hidden
	trail   []handoff // every time the relic changed hands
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
		m.players[id] = &player{id: id, at: town.Market, been: map[town.RoomID]bool{town.Market: true}}
		m.order = append(m.order, id)
	}
	ready := "when you are ready"
	if len(m.order) > 1 {
		ready = "when you are both ready"
	}
	for _, id := range m.order {
		p := m.players[id]
		m.tell(p, Plain, "Last night a courier hid a stolen relic somewhere in town. Be aboard the ferry with it when she sails.")
		if len(m.order) > 1 {
			m.tell(p, Plain, "A rival is after the same relic. Whoever is aboard with it when she sails wins; if nobody is, you both lose.")
		}
		m.tell(p, Plain, "Word on the quay: "+lower(fourPlaces.Text)+" Noted in your journal.")
		m.learn(p, "word on the quay", fourPlaces.Text)
		m.tell(p, Plain, fmt.Sprintf("You are in the %s. The ferry sails %d minutes after the clock starts; it starts %s.",
			m.roomName(p.at), int(cfg.Length/time.Minute), ready)+m.here(p))
	}
	return m, nil
}

// HidingPlace is the room a seed hides the relic in.
func HidingPlace(seed int64) town.RoomID { return pickHideout(seed).Room }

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
	case Watch:
		return m.watch(p, a)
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
		Ready:     p.ready,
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
	for _, q := range m.inRoom(p) {
		s := Seen{ID: q.id, Name: rivalName, Carrying: q.carrying, Doing: m.shown(p, q)}
		if j := q.job; j != nil && j.kind == Watch && j.saw[p.id] {
			s.Watching = j.via
		}
		if j := q.job; j != nil && j.kind == Move {
			s.Via, s.Since, s.Ends = j.via, j.start, j.ends
		}
		o.Others = append(o.Others, s)
	}
	if j := p.job; j != nil {
		o.Doing = &Doing{Kind: j.kind, What: j.what, Since: j.start, Ends: j.ends, Set: j.set, Via: j.via}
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
	o.Map = m.mapFor(p)
	return o, nil
}

// mapFor draws what p has found of the town.
func (m *Match) mapFor(p *player) Map {
	w, h := m.town.Size()
	out := Map{Width: w, Height: h}
	seen := map[town.RoomID]bool{}
	for _, ps := range m.town.Passages() {
		if p.been[ps.A] || p.been[ps.B] {
			out.Passages = append(out.Passages, ps)
			seen[ps.A], seen[ps.B] = true, true
		}
	}
	for _, r := range m.town.Rooms() {
		if p.been[r.ID] || seen[r.ID] {
			out.Rooms = append(out.Rooms, MapRoom{ID: r.ID, Name: r.Name, X: r.X, Y: r.Y, Been: p.been[r.ID]})
		}
	}
	return out
}

// Joined tells the other players that a player has connected to the match,
// or, when again is true, connected again from a new client.
func (m *Match) Joined(id PlayerID, again bool) error {
	m.catchUp()
	p := m.players[id]
	if p == nil {
		return ErrNoPlayer
	}
	text := "Your rival has joined the match."
	if again {
		text = "Your rival has reconnected."
	}
	for _, q := range m.order {
		if q != id {
			m.tell(m.players[q], Plain, text)
		}
	}
	return nil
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
		if id != p.id {
			m.tell(m.players[id], Plain, "Your rival is ready.")
		}
	}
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
// ferry sails. Others in the room are told onlook, if it is not empty.
func (m *Match) begin(p *player, j *job, takes time.Duration, onlook string, done func()) Result {
	if left := m.cfg.Length - m.now; takes > left {
		return refuse(fmt.Sprintf("Too late: %s takes %s and the ferry sails in %s.", j.what, secs(takes), clock(left)))
	}
	j.start, j.ends = m.now, m.now+takes
	j.item = m.schedule(j.ends, rankAction, func() {
		p.job = nil
		done()
	})
	p.job = j
	m.tell(p, Plain, fmt.Sprintf("You start %s (%s).", j.what, secs(takes)))
	if onlook != "" {
		m.tellRoom(p, Plain, onlook)
	}
	return accept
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
	j := &job{kind: Move, what: fmt.Sprintf("walking the %s to the %s", exit.Passage, m.roomName(exit.To)),
		shown: "setting off by the " + exit.Passage, via: exit.Passage}
	onlook := fmt.Sprintf("Your rival sets off by the %s%s.", exit.Passage, bundle(p))
	return m.begin(p, j, exit.Walk, onlook, func() { m.arrive(p, exit) })
}

// arrive puts a walker in the room at the end of a passage. A watch set on
// that entrance catches them if they carry the relic; everyone else watching
// there learns what came in, and by which way.
func (m *Match) arrive(p *player, exit town.Exit) {
	p.at, p.arrivedBy = exit.To, exit.Passage
	p.been[exit.To] = true
	via := exit.Passage
	var catcher *player
	var slipped []string // what the walker learns about the watches they got past
	for _, q := range m.inRoom(p) {
		comes := func(tone Tone, text string) {
			m.show(q, Event{Tone: tone, Text: text, Who: rivalWho, Via: via, In: true})
		}
		w := q.job
		if w == nil || w.kind != Watch {
			comes(Plain, fmt.Sprintf("Your rival comes in by the %s%s.", via, bundle(p)))
			continue
		}
		set := w.setAt <= m.now
		if !set {
			w.saw[p.id] = true
		}
		switch {
		case w.via == via && set && p.carrying && catcher == nil:
			catcher = q
		case w.via == via && set:
			comes(Plain, fmt.Sprintf("Your rival comes in by the %s, empty-handed. You keep watching.", via))
		case w.via == via && p.carrying:
			comes(Warn, fmt.Sprintf("Too early: your rival comes in by the %s with a bundle before your watch is set.", via))
			slipped = append(slipped, fmt.Sprintf("Your rival is still getting ready to watch the %s: you get through with the relic.", via))
		case p.carrying:
			comes(Warn, fmt.Sprintf("Missed: your rival comes in by the %s with a bundle. You are watching the %s.", via, w.via))
			slipped = append(slipped, fmt.Sprintf("Your rival is keeping watch here, but not on the %s: you slip past with the relic.", via))
		default:
			comes(Plain, fmt.Sprintf("Your rival comes in by the %s.", via))
		}
	}
	m.tell(p, Plain, fmt.Sprintf("You come in by the %s to the %s.", via, m.roomName(exit.To))+m.here(p))
	for _, s := range slipped {
		m.tell(p, Found, s)
	}
	if catcher != nil {
		m.catch(catcher, p, via)
	}
}

// catch moves the relic from the carrier to the watcher who caught them, and
// ends the watch.
func (m *Match) catch(w, c *player, via string) {
	m.drop(w)
	m.relicBy, w.carrying, c.carrying = w.id, true, false
	m.trail = append(m.trail, handoff{at: m.now, from: c.id, to: w.id, via: via})
	m.show(w, Event{Tone: Found, Text: fmt.Sprintf("Caught! Your rival comes in by the %s with the relic, into your watch. It is yours now.", via),
		Who: rivalWho, Via: via, In: true})
	m.tell(c, Warn, fmt.Sprintf("Caught! Your rival was watching the %s and takes the relic from you as you come in.", via))
}

func (m *Match) search(p *player) Result {
	room := m.roomName(p.at)
	j := &job{kind: Search, what: "searching the " + room, shown: "searching the room"}
	return m.begin(p, j, m.cfg.Search, "Your rival starts searching the room.", func() {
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
	j := &job{kind: Talk, what: "questioning " + n.name, shown: "questioning " + n.name, with: n}
	return m.begin(p, j, m.cfg.Talk, "Your rival starts questioning "+n.name+".", func() {
		line, s := n.knows.tell(m.hide)
		m.show(p, Event{Tone: Plain, Text: fmt.Sprintf("%s: “%s” Noted in your journal.", upper(n.name), line), Who: n.id, Said: line})
		m.learn(p, n.name, s.Text)
	})
}

func (m *Match) take(p *player) Result {
	switch {
	case p.carrying:
		return refuse("You already carry the relic.")
	case !p.found || p.at != m.hide.Room || m.relicBy != "":
		return refuse("You have not found anything here to take; search first.")
	}
	j := &job{kind: Take, what: "taking the relic", shown: "reaching into a hiding place"}
	return m.begin(p, j, m.cfg.Take, "", func() {
		if m.relicBy != "" {
			m.tell(p, Warn, "The relic is gone before you can take it.")
			return
		}
		m.relicBy, p.carrying = p.id, true
		m.trail = append(m.trail, handoff{at: m.now, to: p.id})
		m.tell(p, Found, "You take the relic and tuck it under your coat.")
		m.tellRoom(p, Plain, "Your rival lifts a wrapped bundle out of a hiding place.")
	})
}

// watch gets a player ready to watch one entrance of their room. Whoever is
// in the room sees which entrance; whoever comes in later only sees someone
// keeping watch.
func (m *Match) watch(p *player, a Action) Result {
	room := m.roomName(p.at)
	switch {
	case a.Via == "":
		return refuse("Say which entrance to watch.")
	case !slices.Contains(m.town.Entrances(p.at), a.Via):
		return refuse(fmt.Sprintf("There is no %s into the %s.", a.Via, room))
	case p.carrying:
		return refuse("You carry the relic yourself; there is nobody to catch.")
	}
	prep := m.cfg.WatchPrep
	if left := m.cfg.Length - m.now; prep > left {
		return refuse(fmt.Sprintf("Too late: getting ready to watch takes %s and the ferry sails in %s.", secs(prep), clock(left)))
	}
	j := &job{kind: Watch, what: "getting ready to watch the " + a.Via, via: a.Via, start: m.now, setAt: m.now + prep,
		until: min(m.now+prep+m.cfg.WatchFor, m.cfg.Length), saw: map[PlayerID]bool{}}
	j.ends = j.setAt
	j.item = m.schedule(j.setAt, rankAction, func() { m.setWatch(p, j) })
	p.job = j
	m.tell(p, Plain, fmt.Sprintf("You start getting ready to watch the %s (%s); then you watch it until %s.",
		a.Via, secs(prep), clock(j.until)))
	for _, q := range m.inRoom(p) {
		j.saw[q.id] = true
		m.tell(q, Plain, fmt.Sprintf("Your rival settles in to watch the %s.", a.Via))
	}
	return accept
}

func (m *Match) setWatch(p *player, j *job) {
	j.set, j.start, j.ends, j.what = true, j.setAt, j.until, "watching the "+j.via
	m.tell(p, Plain, fmt.Sprintf("You are watching the %s now, until %s. Whoever comes in by it with the relic is caught.",
		j.via, clock(j.until)))
	j.item = m.schedule(j.until, rankWatchEnd, func() {
		p.job = nil
		m.tell(p, Plain, fmt.Sprintf("Your watch on the %s ends.", j.via))
	})
}

func (m *Match) board(p *player) Result {
	if p.at != town.Dock {
		return refuse(fmt.Sprintf("The ferry is at the Ferry Dock; you are in the %s.", m.roomName(p.at)))
	}
	j := &job{kind: Board, what: "boarding the ferry", shown: "boarding the ferry"}
	return m.begin(p, j, m.cfg.Board, "Your rival starts boarding the ferry.", func() {
		p.aboard, p.boardedAt = true, m.now
		m.tellRoom(p, Plain, fmt.Sprintf("Your rival steps aboard the ferry%s.", bundle(p)))
		if p.carrying {
			m.tell(p, Found, fmt.Sprintf("You board the ferry with the relic under your coat. She sails at %s.", clock(m.cfg.Length)))
		} else {
			m.tell(p, Warn, fmt.Sprintf("You board the ferry without the relic. There is no getting off; she sails at %s.", clock(m.cfg.Length)))
		}
	})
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
			m.show(p, Event{Tone: Warn, Text: fmt.Sprintf("%s walks off by the %s before answering you.", upper(n.name), via),
				Who: n.id, Via: via})
		case p.at == from:
			m.show(p, Event{Tone: Plain, Text: fmt.Sprintf("%s leaves by the %s.", upper(n.name), via), Who: n.id, Via: via})
		case p.at == exit.To:
			m.show(p, Event{Tone: Plain, Text: fmt.Sprintf("%s comes in by the %s.", upper(n.name), via), Who: n.id, Via: via,
				In: true})
		}
	}
}

func (m *Match) depart() {
	m.state = Over
	m.queue = nil
	for _, id := range m.order {
		m.players[id].job = nil
	}
	for _, id := range m.order {
		p := m.players[id]
		p.outcome = m.outcomeFor(p)
		m.tell(p, Final, fmt.Sprintf("The ferry sails at %s. %s", clock(m.now), p.outcome.Headline))
	}
}

func (m *Match) outcomeFor(p *player) *Outcome {
	o := &Outcome{Won: p.aboard && p.carrying}
	var winner *player
	for _, id := range m.order {
		if q := m.players[id]; q.aboard && q.carrying {
			winner = q
		}
	}
	where := m.roomName(p.at)
	switch {
	case o.Won:
		o.Headline = "You win: you were aboard with the relic when she sailed."
	case winner != nil:
		o.Headline = "You lose: your rival sailed with the relic."
	case p.aboard:
		o.Headline = "You lose: you were aboard, but without the relic."
	case p.carrying:
		o.Headline = fmt.Sprintf("You lose: she sailed while you stood in the %s with the relic.", where)
	default:
		o.Headline = "You lose: she sailed without you and without the relic."
	}
	o.Facts = append(o.Facts, fmt.Sprintf("The ferry sailed at %s.", clock(m.cfg.Length)))
	for _, id := range m.order {
		q := m.players[id]
		who := "You"
		if q != p {
			who = upper(rivalName)
		}
		if q.aboard {
			o.Facts = append(o.Facts, fmt.Sprintf("%s boarded at %s.", who, clock(q.boardedAt)))
		} else {
			o.Facts = append(o.Facts, fmt.Sprintf("%s %s in the %s, not aboard.", who, was(q == p), m.roomName(q.at)))
		}
	}
	for _, h := range m.trail {
		switch {
		case h.from == "":
			o.Facts = append(o.Facts, fmt.Sprintf("%s took the relic from its hiding place at %s.", m.who(p, h.to), clock(h.at)))
		case h.to == p.id:
			o.Facts = append(o.Facts, fmt.Sprintf("You caught your rival at the %s at %s and took the relic.", h.via, clock(h.at)))
		default:
			o.Facts = append(o.Facts, fmt.Sprintf("Your rival caught you at the %s at %s and took the relic.", h.via, clock(h.at)))
		}
	}
	if winner == nil && len(m.order) > 1 {
		o.Facts = append(o.Facts, "Nobody was aboard with the relic, so you both lose.")
	}
	o.Facts = append(o.Facts, fmt.Sprintf("The relic was hidden in the %s, %s (seed %d).",
		m.roomName(m.hide.Room), m.hide.Spot, m.cfg.Seed))
	return o
}

// who names a player as the viewer says it at the start of a sentence.
func (m *Match) who(viewer *player, id PlayerID) string {
	if id == viewer.id {
		return "You"
	}
	return upper(rivalName)
}

func was(you bool) string {
	if you {
		return "were"
	}
	return "was"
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
	if len(m.order) > 1 && !p.carrying {
		until := min(m.now+m.cfg.WatchPrep+m.cfg.WatchFor, m.cfg.Length)
		for _, e := range o.Exits {
			out = append(out, Option{ID: "watch:" + e.Passage, Label: "watch the " + e.Passage, Takes: m.cfg.WatchPrep,
				Until: until, Action: Action{Kind: Watch, Via: e.Passage}})
		}
	}
	return out
}

// inRoom lists the other players in p's room.
func (m *Match) inRoom(p *player) []*player {
	var out []*player
	for _, id := range m.order {
		if q := m.players[id]; q != p && q.at == p.at {
			out = append(out, q)
		}
	}
	return out
}

// shown is what viewer can see q doing.
func (m *Match) shown(viewer, q *player) string {
	j := q.job
	switch {
	case q.aboard:
		return "aboard the ferry"
	case j == nil:
		return ""
	case j.kind != Watch:
		return j.shown
	case !j.saw[viewer.id]:
		return "keeping watch"
	case j.set:
		return "watching the " + j.via
	}
	return "getting ready to watch the " + j.via
}

func bundle(p *player) string {
	if p.carrying {
		return ", carrying a wrapped bundle"
	}
	return ""
}

func (m *Match) tell(p *player, tone Tone, text string) {
	m.show(p, Event{Tone: tone, Text: text})
}

// show adds an event to p's list, numbered and timed now.
func (m *Match) show(p *player, e Event) {
	e.Seq, e.At = len(p.events)+1, m.now
	p.events = append(p.events, e)
}

func (m *Match) tellAll(tone Tone, text string) {
	for _, id := range m.order {
		m.tell(m.players[id], tone, text)
	}
}

// tellRoom tells the other players in p's room.
func (m *Match) tellRoom(p *player, tone Tone, text string) {
	for _, q := range m.inRoom(p) {
		m.tell(q, tone, text)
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

// here names who else is in the player's room, as sentences with a leading
// space, or "".
func (m *Match) here(p *player) string {
	var names []string
	for _, n := range m.people {
		if n.at == p.at {
			names = append(names, n.name)
		}
	}
	var s string
	switch len(names) {
	case 0:
	case 1:
		s = " " + upper(names[0]) + " is here."
	default:
		s = " " + upper(strings.Join(names[:len(names)-1], ", ")+" and "+names[len(names)-1]) + " are here."
	}
	for _, q := range m.inRoom(p) {
		var bits []string
		if q.carrying {
			bits = append(bits, "carrying a wrapped bundle")
		}
		if d := m.shown(p, q); d != "" {
			bits = append(bits, d)
		}
		s += " " + upper(rivalName) + " is here"
		if len(bits) > 0 {
			s += ", " + strings.Join(bits, " and ")
		}
		s += "."
	}
	return s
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
