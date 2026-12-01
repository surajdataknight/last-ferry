package seat

import (
	"fmt"
	"time"

	"github.com/surajdataknight/last-ferry/internal/match"
)

// View is what every tool returns: how an action request went, if it was
// one, and everything the rival can see right now. It is built from the same
// observation the terminal shows the human player, so both see the same facts.
type View struct {
	Result string  `json:"result,omitempty" jsonschema:"for an action: accepted or refused"`
	Reason string  `json:"reason,omitempty" jsonschema:"why the action was refused"`
	Waited *Waited `json:"waited,omitempty" jsonschema:"for wait_for_event: how long it waited and why it returned"`

	Match      string   `json:"match" jsonschema:"waiting (the clock has not started), running or over"`
	Ready      bool     `json:"you_are_ready"`
	Clock      string   `json:"clock" jsonschema:"match time since the clock started, m:ss"`
	FerrySails string   `json:"ferry_sails" jsonschema:"match time the ferry sails, m:ss"`
	TimeLeft   string   `json:"time_left" jsonschema:"time left until the ferry sails, m:ss"`
	Bells      []string `json:"bells" jsonschema:"match times of the first, second and last ferry bell"`

	Room        string   `json:"room"`
	Description string   `json:"description"`
	CameInBy    string   `json:"came_in_by,omitempty" jsonschema:"the entrance you came into this room by"`
	Exits       []Exit   `json:"exits"`
	People      []Person `json:"people,omitempty" jsonschema:"townsfolk in your room"`
	RivalHere   *Rival   `json:"rival_here,omitempty" jsonschema:"the other player, shown only while they are in your room"`
	Carrying    bool     `json:"you_carry_the_relic"`
	Aboard      bool     `json:"you_are_aboard"`
	Doing       *Doing   `json:"doing,omitempty" jsonschema:"your action in progress"`
	Actions     []Act    `json:"actions" jsonschema:"what you can ask for now, as tool calls"`
	Journal     []Clue   `json:"journal" jsonschema:"every clue you have learned"`
	News        []News   `json:"news" jsonschema:"what you saw, heard or did since your last call, oldest first"`
	Outcome     *Outcome `json:"outcome,omitempty" jsonschema:"the frozen result, once the ferry has sailed"`
}

// Waited says how a wait_for_event call ended.
type Waited struct {
	Seconds int    `json:"seconds"`
	Ended   string `json:"ended" jsonschema:"news, timeout or match over"`
}

// Exit is a way out of the room.
type Exit struct {
	Entrance    string `json:"entrance" jsonschema:"the passage's name: use it with move, and with intercept on this side"`
	To          string `json:"to"`
	Direction   string `json:"direction"`
	WalkSeconds int    `json:"walk_seconds"`
}

// Person is someone from the town in the room.
type Person struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Rival is the other player, as far as you can see them.
type Rival struct {
	Carrying bool   `json:"carrying_a_wrapped_bundle" jsonschema:"the bundle is the relic"`
	Doing    string `json:"doing,omitempty"`
	Watching string `json:"watching,omitempty" jsonschema:"the entrance they watch, shown only if you saw them get ready"`
}

// Doing is the action in progress.
type Doing struct {
	Action      string `json:"action"`
	What        string `json:"what"`
	SecondsLeft int    `json:"seconds_left" jsonschema:"until it finishes; for a watch, until it is set and then until it ends"`
	WatchSet    bool   `json:"watch_set,omitempty"`
}

// Act is one action the rival can ask for now.
type Act struct {
	Tool      string `json:"tool"`
	Entrance  string `json:"entrance,omitempty"`
	Person    string `json:"person,omitempty"`
	Label     string `json:"label"`
	Seconds   int    `json:"seconds,omitempty" jsonschema:"match time it takes"`
	WatchEnds string `json:"watch_ends,omitempty" jsonschema:"for intercept: when the watch would end if started now, m:ss"`
}

// Clue is one line of the journal.
type Clue struct {
	At   string `json:"at"`
	From string `json:"from"`
	Text string `json:"text"`
}

// News is one event.
type News struct {
	At   string `json:"at"`
	Kind string `json:"kind,omitempty" jsonschema:"bell, warn, found or result; empty for plain news"`
	Text string `json:"text"`
}

// Outcome is the frozen result.
type Outcome struct {
	Won      bool     `json:"you_won"`
	Headline string   `json:"headline"`
	Facts    []string `json:"facts"`
}

func view(o match.Observation) View {
	v := View{
		Match:       string(o.State),
		Ready:       o.Ready,
		Clock:       clock(o.Clock),
		FerrySails:  clock(o.Departs),
		TimeLeft:    clock(o.Departs - o.Clock),
		Bells:       []string{},
		Room:        o.Room.Name,
		Description: o.Room.Description,
		CameInBy:    o.ArrivedBy,
		Exits:       []Exit{},
		Carrying:    o.Carrying,
		Aboard:      o.Aboard,
		Actions:     actions(o),
		Journal:     []Clue{},
		News:        []News{},
	}
	for _, b := range o.Bells {
		v.Bells = append(v.Bells, clock(b))
	}
	for _, e := range o.Exits {
		v.Exits = append(v.Exits, Exit{Entrance: e.Passage, To: e.To, Direction: string(e.Dir), WalkSeconds: secs(e.Walk)})
	}
	for _, p := range o.People {
		v.People = append(v.People, Person{ID: p.ID, Name: p.Name})
	}
	for _, s := range o.Others {
		v.RivalHere = &Rival{Carrying: s.Carrying, Doing: s.Doing, Watching: s.Watching}
	}
	if d := o.Doing; d != nil {
		v.Doing = &Doing{Action: tool(d.Kind), What: d.What, SecondsLeft: secs(d.Ends - o.Clock), WatchSet: d.Set}
	}
	for _, e := range o.Journal {
		v.Journal = append(v.Journal, Clue{At: clock(e.At), From: e.From, Text: e.Text})
	}
	for _, e := range o.Events {
		n := News{At: clock(e.At), Text: e.Text}
		if e.Tone != match.Plain {
			n.Kind = string(e.Tone)
		}
		v.News = append(v.News, n)
	}
	if out := o.Outcome; out != nil {
		v.Outcome = &Outcome{Won: out.Won, Headline: out.Headline, Facts: out.Facts}
	}
	return v
}

// actions lists what the rival can ask for. Before the clock it is only
// ready; while busy, only stop, since everything else is refused until the
// action finishes.
func actions(o match.Observation) []Act {
	out := []Act{}
	switch {
	case o.State == match.Waiting && !o.Ready:
		return append(out, Act{Tool: "ready", Label: "say you are ready; the clock starts when both players are"})
	case o.State != match.Running || o.Aboard:
		return out
	case o.Doing != nil:
		return append(out, Act{Tool: "stop", Label: "stop " + o.Doing.What})
	}
	for _, op := range o.Options {
		a := Act{Tool: tool(op.Action.Kind), Label: op.Label, Seconds: secs(op.Takes)}
		switch op.Action.Kind {
		case match.Move:
			a.Entrance = op.Action.Via
		case match.Talk:
			a.Person = op.Action.Person
		case match.Watch:
			a.Entrance, a.WatchEnds = op.Action.Via, clock(op.Until)
		}
		out = append(out, a)
	}
	return out
}

// tool names an action kind as the rival's tool for it.
func tool(k match.Kind) string {
	if k == match.Watch {
		return "intercept"
	}
	return string(k)
}

func clock(d time.Duration) string {
	s := int(d / time.Second)
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}

// secs rounds up, so an action with a moment left still shows 1.
func secs(d time.Duration) int { return int((d + time.Second - 1) / time.Second) }
