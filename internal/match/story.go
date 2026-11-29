package match

import (
	"math/rand/v2"
	"slices"
	"time"

	"github.com/surajdataknight/last-ferry/internal/town"
)

// Hideout is one place the relic can be hidden.
type Hideout struct {
	Room town.RoomID
	Spot string // where exactly, told to whoever finds it
}

var hideouts = []Hideout{
	{town.Inn, "inside the cold bread oven behind the bar"},
	{town.Ropewalk, "coiled inside a drum of tarred rope"},
	{town.Warehouse, "in a crate whose customs seal was cut and glued back"},
	{town.Customs, "behind a loose panel under the stamp counter"},
}

// pickHideout turns a seed into a hiding place.
func pickHideout(seed int64) Hideout {
	r := rand.New(rand.NewPCG(uint64(seed), 0x1a57f3))
	return hideouts[r.IntN(len(hideouts))]
}

// Statement is a clue as it goes into a journal. The same sentence always
// means the same hiding places, whatever the seed.
type Statement struct {
	Text string
	Fits []town.RoomID
}

// The clue sentences. Every one is checked against the hiding places by a test.
var (
	fourPlaces = Statement{
		"The relic is hidden in the Lantern Inn, the Ropewalk, the Bonded Warehouse or the Customs House.",
		[]town.RoomID{town.Inn, town.Ropewalk, town.Warehouse, town.Customs},
	}
	besideCanal   = Statement{"The relic is hidden beside the canal.", []town.RoomID{town.Ropewalk, town.Warehouse}}
	awayFromCanal = Statement{"The relic is not hidden beside the canal.", []town.RoomID{town.Inn, town.Customs}}
	customsKeys   = Statement{"The relic is hidden where customs keeps the keys.", []town.RoomID{town.Warehouse, town.Customs}}
	noCustomsKey  = Statement{"The relic is hidden where customs has no key.", []town.RoomID{town.Inn, town.Ropewalk}}
)

// Statements lists every clue sentence a player can learn.
var Statements = []Statement{fourPlaces, besideCanal, awayFromCanal, customsKeys, noCustomsKey}

// fact is a yes-or-no question about the hiding place; exactly one of its
// two statements is true in a match.
type fact struct{ yes, no Statement }

var (
	canal = fact{besideCanal, awayFromCanal}
	keys  = fact{customsKeys, noCustomsKey}
)

func (f fact) about(h Hideout) (Statement, bool) {
	if slices.Contains(f.yes.Fits, h.Room) {
		return f.yes, true
	}
	return f.no, false
}

// clue is one source of a fact: what is said or found when it is true and
// when it is false.
type clue struct {
	fact    fact
	yes, no string
}

func (c clue) tell(h Hideout) (string, Statement) {
	s, ok := c.fact.about(h)
	if ok {
		return c.yes, s
	}
	return c.no, s
}

// dockNote is found by searching the ferry dock.
var dockNote = clue{keys, "Left it where customs keeps the keys.", "Left it where customs has no key."}

// step is one walk in a person's routine: through a passage, a set time
// after one of the bells.
type step struct {
	bell  int // 1, 2 or 3
	after time.Duration
	via   string
}

type local struct {
	id, name string
	at       town.RoomID
	route    []step
	knows    clue
}

// newPeople returns the townsfolk at the start of a match. Each fact has two
// sources, so missing one witness still leaves a lead.
func newPeople() []*local {
	return []*local{
		{
			id: "porter", name: "the porter", at: town.Market,
			route: []step{{1, 20 * time.Second, "market stairs"}},
			knows: clue{canal,
				"Your man came up off the towpath at first light, boots black with canal mud. Whatever he carried, he hid it beside the canal.",
				"Your man came by at first light with his boots dry as a bone. Whatever he carried, he never took it near the canal."},
		},
		{
			id: "clerk", name: "the customs clerk", at: town.Customs,
			route: []step{{2, 20 * time.Second, "customs gate"}},
			knows: clue{keys,
				"Someone had my keys off the hook last night and hung them back wrong. Look where customs keeps the keys.",
				"My keys never left my belt. Wherever it is, customs has no key to it."},
		},
		{
			id: "lamplighter", name: "the lamplighter", at: town.Bridge,
			route: []step{
				{1, 40 * time.Second, "towpath"},
				{1, 70 * time.Second, "net alley"},
				{2, 10 * time.Second, "inn door"},
			},
			knows: clue{canal,
				"I trim every lamp along the water. Last night one was put out where a man had stopped with a parcel. It's beside the canal, mark me.",
				"I walked the canal all night with my pole. Nobody stopped by the water. Whatever you're after, it isn't beside the canal."},
		},
	}
}
