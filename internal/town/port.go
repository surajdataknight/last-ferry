package town

import "time"

// Room ids of the port town.
const (
	Market    RoomID = "market"
	Inn       RoomID = "inn"
	Ropewalk  RoomID = "ropewalk"
	Bridge    RoomID = "bridge"
	Warehouse RoomID = "warehouse"
	Customs   RoomID = "customs"
	Dock      RoomID = "dock"
)

// Port builds the one hand-authored town.
//
//	                    Ropewalk ─towpath─ Canal Bridge ─wharf lane─ Bonded Warehouse
//	                       │                    │
//	                   net alley           bridge road
//	                       │                    │
//	Lantern Inn ─inn door─ Fish Market     Customs House
//	                       │                    │
//	                 market stairs         customs gate
//	                       │                    │
//	                       └──── Ferry Dock ────┘
//
// The dock has two entrances, and the market, ropewalk, bridge, customs house
// and dock form a loop, so someone who cuts through the market can reach the
// dock ahead of a walker on the long side. Each room's X and Y follow this
// drawing.
func Port() *Town {
	t, err := New(portRooms, portPassages)
	if err != nil {
		panic("port town: " + err.Error())
	}
	return t
}

var portRooms = []Room{
	{
		ID:   Market,
		X:    2,
		Y:    2,
		Name: "Fish Market",
		Description: "Wet cobbles, gull noise and the smell of yesterday's catch. Net Alley runs north " +
			"to the ropewalk, the Lantern Inn's door is just west, and the market stairs drop south " +
			"to the ferry dock.",
	},
	{
		ID:   Inn,
		X:    0,
		Y:    2,
		Name: "Lantern Inn",
		Description: "A smoky taproom with salt-stained windows and a fire that never quite catches. " +
			"The only door leads east, back into the fish market.",
	},
	{
		ID:   Ropewalk,
		X:    2,
		Y:    0,
		Name: "Ropewalk",
		Description: "A long, low shed where rope is laid out in straight lines and the floor is " +
			"sticky with tar. The south door opens on Net Alley; the east end gives onto the " +
			"towpath along the canal.",
	},
	{
		ID:   Bridge,
		X:    4,
		Y:    0,
		Name: "Canal Bridge",
		Description: "A humpbacked stone bridge over the canal. The towpath runs west to the " +
			"ropewalk, Wharf Lane heads east to the bonded warehouse, and Bridge Road goes south " +
			"to the customs house.",
	},
	{
		ID:   Warehouse,
		X:    6,
		Y:    0,
		Name: "Bonded Warehouse",
		Description: "Crates stacked to the rafters, every one under a customs seal, and customs keeps " +
			"the only key. The canal laps at the loading door; Wharf Lane, to the west, is the only " +
			"way out.",
	},
	{
		ID:   Customs,
		X:    4,
		Y:    2,
		Name: "Customs House",
		Description: "Ledgers, rubber stamps and a ring of customs keys on a hook behind the counter. " +
			"Bridge Road leaves north toward the canal; the customs gate opens south onto the ferry " +
			"dock.",
	},
	{
		ID:   Dock,
		X:    3,
		Y:    4,
		Name: "Ferry Dock",
		Description: "The ferry's berth: bollards, coiled line and open harbour to the south. " +
			"Only two ways reach it from town: the market stairs come down at the west end, and " +
			"the customs gate opens at the east end.",
	},
}

// walk times are on the match clock; the long side of the loop costs
// noticeably more than cutting through the market.
var portPassages = []Passage{
	{Name: "inn door", A: Market, FromA: West, B: Inn, FromB: East, Walk: 10 * time.Second},
	{Name: "net alley", A: Market, FromA: North, B: Ropewalk, FromB: South, Walk: 30 * time.Second},
	{Name: "market stairs", A: Market, FromA: South, B: Dock, FromB: West, Walk: 20 * time.Second},
	{Name: "towpath", A: Ropewalk, FromA: East, B: Bridge, FromB: West, Walk: 40 * time.Second},
	{Name: "wharf lane", A: Bridge, FromA: East, B: Warehouse, FromB: West, Walk: 30 * time.Second},
	{Name: "bridge road", A: Bridge, FromA: South, B: Customs, FromB: North, Walk: 30 * time.Second},
	{Name: "customs gate", A: Customs, FromA: South, B: Dock, FromB: East, Walk: 20 * time.Second},
}
