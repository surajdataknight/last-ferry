package web

import (
	"time"

	"github.com/surajdataknight/last-ferry/internal/match"
)

// View is what the page gets four times a second: one player's observation,
// with every time in milliseconds of match time. It is built from the same
// observation the terminal and the rival's seat use.
type View struct {
	Match     Info     `json:"match"`
	State     string   `json:"state"`
	Ready     bool     `json:"ready"`
	Clock     int64    `json:"clock"`
	Departs   int64    `json:"departs"`
	Bells     []int64  `json:"bells"`
	Room      Room     `json:"room"`
	ArrivedBy string   `json:"arrived_by"`
	People    []Person `json:"people"`
	Others    []Other  `json:"others"`
	Carrying  bool     `json:"carrying"`
	Aboard    bool     `json:"aboard"`
	Doing     *Doing   `json:"doing"`
	Options   []Option `json:"options"`
	Journal   []Entry  `json:"journal"`
	Events    []Event  `json:"events"`
	Cursor    int      `json:"cursor"`
	Outcome   *Outcome `json:"outcome"`
	Map       Map      `json:"map"`
}

// Room is the room you stand in.
type Room struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

// Person is someone from the town in your room.
type Person struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Other is the other player while they are in your room.
type Other struct {
	Name     string `json:"name"`
	Carrying bool   `json:"carrying"`
	Doing    string `json:"doing"`
	Watching string `json:"watching"`
	Via      string `json:"via"`   // the passage of a walk they set off on in front of you
	Since    int64  `json:"since"` // that walk's start
	Ends     int64  `json:"ends"`  // and end
}

// Doing is your action in progress.
type Doing struct {
	Kind  string `json:"kind"`
	What  string `json:"what"`
	Since int64  `json:"since"`
	Ends  int64  `json:"ends"`
	Set   bool   `json:"set"`
	Via   string `json:"via"`
}

// Option is an action you can ask for here.
type Option struct {
	ID     string `json:"id"`
	Kind   string `json:"kind"`
	Dir    string `json:"dir"`
	Via    string `json:"via"`
	Person string `json:"person"`
	Label  string `json:"label"`
	Takes  int64  `json:"takes"`
	Until  int64  `json:"until"`
}

// Entry is a clue in your journal.
type Entry struct {
	At   int64  `json:"at"`
	From string `json:"from"`
	Text string `json:"text"`
}

// Event is one thing you saw, heard or did. Who, via, in and said tell the
// page whom to draw coming, going or speaking.
type Event struct {
	Seq  int    `json:"seq"`
	At   int64  `json:"at"`
	Tone string `json:"tone"`
	Text string `json:"text"`
	Who  string `json:"who"`
	Via  string `json:"via"`
	In   bool   `json:"in"`
	Said string `json:"said"`
}

// Outcome is your frozen result.
type Outcome struct {
	Won      bool     `json:"won"`
	Headline string   `json:"headline"`
	Facts    []string `json:"facts"`
}

// Map is the part of the town you have found.
type Map struct {
	Width    int          `json:"width"`
	Height   int          `json:"height"`
	Rooms    []MapRoom    `json:"rooms"`
	Passages []MapPassage `json:"passages"`
}

// MapRoom is a room on your map.
type MapRoom struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	X    int    `json:"x"`
	Y    int    `json:"y"`
	Been bool   `json:"been"`
}

// MapPassage is a passage on your map: from_a is the way it leaves room a,
// from_b the way it leaves room b.
type MapPassage struct {
	Name  string `json:"name"`
	A     string `json:"a"`
	B     string `json:"b"`
	FromA string `json:"from_a"`
	FromB string `json:"from_b"`
}

func ms(d time.Duration) int64 { return d.Milliseconds() }

func view(o match.Observation, info Info) View {
	v := View{
		Match:     info,
		State:     string(o.State),
		Ready:     o.Ready,
		Clock:     ms(o.Clock),
		Departs:   ms(o.Departs),
		Bells:     []int64{},
		Room:      Room{ID: string(o.Room.ID), Name: o.Room.Name, Description: o.Room.Description},
		ArrivedBy: o.ArrivedBy,
		People:    []Person{},
		Others:    []Other{},
		Carrying:  o.Carrying,
		Aboard:    o.Aboard,
		Options:   []Option{},
		Journal:   []Entry{},
		Events:    []Event{},
		Cursor:    o.Cursor,
		Map: Map{Width: o.Map.Width, Height: o.Map.Height, Rooms: []MapRoom{},
			Passages: []MapPassage{}},
	}
	for _, b := range o.Bells {
		v.Bells = append(v.Bells, ms(b))
	}
	for _, p := range o.People {
		v.People = append(v.People, Person{ID: p.ID, Name: p.Name})
	}
	for _, s := range o.Others {
		v.Others = append(v.Others, Other{Name: s.Name, Carrying: s.Carrying, Doing: s.Doing, Watching: s.Watching,
			Via: s.Via, Since: ms(s.Since), Ends: ms(s.Ends)})
	}
	if d := o.Doing; d != nil {
		v.Doing = &Doing{Kind: string(d.Kind), What: d.What, Since: ms(d.Since), Ends: ms(d.Ends), Set: d.Set, Via: d.Via}
	}
	for _, op := range o.Options {
		v.Options = append(v.Options, Option{ID: op.ID, Kind: string(op.Action.Kind), Dir: string(op.Action.Dir),
			Via: op.Action.Via, Person: op.Action.Person, Label: op.Label, Takes: ms(op.Takes), Until: ms(op.Until)})
	}
	for _, e := range o.Journal {
		v.Journal = append(v.Journal, Entry{At: ms(e.At), From: e.From, Text: e.Text})
	}
	for _, e := range o.Events {
		v.Events = append(v.Events, Event{Seq: e.Seq, At: ms(e.At), Tone: string(e.Tone), Text: e.Text,
			Who: e.Who, Via: e.Via, In: e.In, Said: e.Said})
	}
	if out := o.Outcome; out != nil {
		v.Outcome = &Outcome{Won: out.Won, Headline: out.Headline, Facts: append([]string{}, out.Facts...)}
	}
	for _, r := range o.Map.Rooms {
		v.Map.Rooms = append(v.Map.Rooms, MapRoom{ID: string(r.ID), Name: r.Name, X: r.X, Y: r.Y, Been: r.Been})
	}
	for _, p := range o.Map.Passages {
		v.Map.Passages = append(v.Map.Passages, MapPassage{Name: p.Name, A: string(p.A), B: string(p.B),
			FromA: string(p.FromA), FromB: string(p.FromB)})
	}
	return v
}
