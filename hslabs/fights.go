package hslabs

// #include <hslabs.h>
import "C"

// HeldOrder is an order a corporation holds for a later tick of its White Star: a move, jump or module use its players
// set ahead in the time machine.
type HeldOrder struct {
	Subtick int      // the tick it runs at
	Player  PlayerID // whose it is
	Command string   // its type, such as "SetStaticObjectWaypoint"
	Target  ObjectID // the object it acts on, such as a moved ship's fleet; None for none
}

// FightEventKind is what became of a ship in a fight.
type FightEventKind int

// The kinds of fight event.
const (
	FightKill    FightEventKind = iota // a Cerberus ship destroyed, credited to the player the game gives the kill's influence
	FightLoss                          // a player's Transport, Miner or Battleship destroyed
	FightJump                          // a player's Transport, Miner or Battleship new in the star
	FightRefresh                       // one destroyed and back (Refresh Ship)
)

// String gives the kind as a word: "kill", "loss", "jump" or "refresh".
func (k FightEventKind) String() string {
	switch k {
	case FightKill:
		return "kill"
	case FightLoss:
		return "loss"
	case FightJump:
		return "jump"
	case FightRefresh:
		return "refresh"
	}
	return "unknown"
}

// FightEvent is one event of a fight.
type FightEvent struct {
	Kind  FightEventKind
	Ship  string   // its data name, such as "Battleship"
	Level int      // its level
	Owner PlayerID // its player; 0 for a Cerberus ship
	By    PlayerID // a kill: the player credited; a loss: the player who last damaged it; else 0
	Cost  int      // a jump or refresh: the hydrogen it cost; -1 while the player's Red Star level is unknown
}

// FightTally is what one player dealt, took and gathered while fights were recorded.
type FightTally struct {
	Player            PlayerID
	ToCerberus        int64 // hit points dealt to Cerberus ships
	ToBases           int64 // hit points dealt to Cerberus bases
	Received          int64 // hit points the player's ships took from Cerberus
	HydrogenMined     int64 // hydrogen the player's Miners took from fields
	HydrogenUploaded  int64 // hydrogen a Hydrogen Upload module gave the player
	HydrogenDelivered int64 // hydrogen a Miner delivered at the player's planet
}

// StopVisit gives up a visit under way, as the game does when a star does not open: the client stays in the star it
// is in. It sends nothing, and returns a *RefusedError when no visit is under way.
func (c *Client) StopVisit() error {
	_, err := c.call(func(o *C.hslabs_outcome) C.hslabs_result { return C.hslabs_stop_visit(c.c, o) })
	return err
}

// HeldOrders gives the held orders the last answer to AskForHeldOrders gave, by tick then in the answer's order, and
// how many answers have come.
func (c *Client) HeldOrders() ([]HeldOrder, int, error) {
	if c.c == nil {
		return nil, 0, ErrClosed
	}
	var orders []C.hslabs_held_order
	var count, answers C.int
	var r C.hslabs_result
	run(func() {
		r = C.hslabs_read_held_orders(c.c, nil, 0, &count, &answers)
		if r != C.HSLABS_OK || count == 0 {
			return
		}
		orders = make([]C.hslabs_held_order, int(count))
		r = C.hslabs_read_held_orders(c.c, &orders[0], count, &count, &answers)
		orders = orders[:min(int(count), len(orders))]
	})
	if err := errorOf(result(r), "", ""); err != nil {
		return nil, 0, err
	}
	return heldOrdersOf(orders), int(answers), nil
}

func heldOrdersOf(orders []C.hslabs_held_order) []HeldOrder {
	held := make([]HeldOrder, 0, len(orders))
	for i := range orders {
		o := &orders[i]
		held = append(held, HeldOrder{
			Subtick: int(o.subtick), Player: PlayerID(o.player), Command: C.GoString(&o.command[0]),
			Target: ObjectID(o.target),
		})
	}
	return held
}

// MemberLevels gives each corporation member's Red Star level (1 plus their highest Red Star) the answers to
// AskForMembers have given in this process, and how many answers have come.
func (c *Client) MemberLevels() (map[PlayerID]int, int, error) {
	if c.c == nil {
		return nil, 0, ErrClosed
	}
	var players []C.int64_t
	var levels []C.int
	var count, answers C.int
	var r C.hslabs_result
	run(func() {
		r = C.hslabs_read_member_levels(c.c, nil, nil, 0, &count, &answers)
		if r != C.HSLABS_OK || count == 0 {
			return
		}
		players = make([]C.int64_t, int(count))
		levels = make([]C.int, int(count))
		r = C.hslabs_read_member_levels(c.c, &players[0], &levels[0], count, &count, &answers)
		n := min(int(count), len(players))
		players, levels = players[:n], levels[:n]
	})
	if err := errorOf(result(r), "", ""); err != nil {
		return nil, 0, err
	}
	found := make(map[PlayerID]int, len(players))
	for i, player := range players {
		found[PlayerID(player)] = int(levels[i])
	}
	return found, int(answers), nil
}

// RecordFights follows the fights in the stars the client ticks while on, as the game's own code destroys, brings in
// and damages ships: the events TakeFightEvents gives and the tallies TakeFightTallies gives. Ships in the star when it
// starts, or after the server replaced the star, are taken as present. It sends nothing.
func (c *Client) RecordFights(on bool) {
	if c.c == nil {
		return
	}
	run(func() { C.hslabs_record_fights(c.c, cbool(on)) })
}

// fightBatch is how many events or tallies one call reads; the rest wait for the next.
const fightBatch = 64

// TakeFightEvents steps the fight tracker on the client's star and gives the events since the last call. Call it
// about every quarter second, between steps.
func (c *Client) TakeFightEvents() ([]FightEvent, error) {
	if c.c == nil {
		return nil, ErrClosed
	}
	var taken []FightEvent
	var r C.hslabs_result
	run(func() {
		var batch [fightBatch]C.hslabs_fight_event
		for {
			var count C.int
			r = C.hslabs_take_fight_events(c.c, &batch[0], fightBatch, &count)
			if r != C.HSLABS_OK {
				return
			}
			for i := range int(count) {
				e := &batch[i]
				taken = append(taken, FightEvent{
					Kind: FightEventKind(e.kind), Ship: C.GoString(&e.ship[0]), Level: int(e.level),
					Owner: PlayerID(e.owner), By: PlayerID(e.by), Cost: int(e.cost),
				})
			}
			if int(count) < fightBatch {
				return
			}
		}
	})
	if err := errorOf(result(r), "", ""); err != nil {
		return taken, err
	}
	return taken, nil
}

// TakeFightTallies gives each player's tally since the last call; the counts start again from zeros (but for a part
// of a unit of hydrogen mined).
func (c *Client) TakeFightTallies() ([]FightTally, error) {
	if c.c == nil {
		return nil, ErrClosed
	}
	var taken []FightTally
	var r C.hslabs_result
	run(func() {
		var batch [fightBatch]C.hslabs_fight_tally
		for {
			var count C.int
			r = C.hslabs_take_fight_tallies(c.c, &batch[0], fightBatch, &count)
			if r != C.HSLABS_OK {
				return
			}
			for i := range int(count) {
				t := &batch[i]
				taken = append(taken, FightTally{
					Player: PlayerID(t.player), ToCerberus: int64(t.to_cerberus), ToBases: int64(t.to_bases),
					Received: int64(t.received), HydrogenMined: int64(t.hydrogen_mined),
					HydrogenUploaded: int64(t.hydrogen_uploaded), HydrogenDelivered: int64(t.hydrogen_delivered),
				})
			}
			if int(count) < fightBatch {
				return
			}
		}
	})
	if err := errorOf(result(r), "", ""); err != nil {
		return taken, err
	}
	return taken, nil
}

// DepartureKind is how a ship left a star.
type DepartureKind int

// The ways a ship leaves a star.
const (
	LeftDestroyed  DepartureKind = iota // destroyed in combat
	LeftExpired                         // destroyed otherwise: a drone at the end of its lifetime
	LeftJumpedAway                      // jumped to another star
	LeftDisbanded                       // disbanded by its player
	LeftRemoved                         // taken away by the star itself
)

// String gives the kind as a word: "destroyed", "expired", "jumped", "disbanded" or "removed".
func (k DepartureKind) String() string {
	switch k {
	case LeftDestroyed:
		return "destroyed"
	case LeftExpired:
		return "expired"
	case LeftJumpedAway:
		return "jumped"
	case LeftDisbanded:
		return "disbanded"
	case LeftRemoved:
		return "removed"
	}
	return "unknown"
}

// Departure is a ship that left the client's star, as the game told it while it left.
type Departure struct {
	Ship        ObjectID
	Owner       PlayerID // 0 for Cerberus
	Type        string   // its data name, such as "Battleship"
	Level       int      // ShipUpgradeLevel, from 0
	Drone       bool
	LastDamager PlayerID // the player the game credits; 0 for none
	How         DepartureKind
}

// TakeDepartures gives the ships that left the client's star since the last call while RecordFights was on, in the
// order they left.
func (c *Client) TakeDepartures() ([]Departure, error) {
	if c.c == nil {
		return nil, ErrClosed
	}
	var taken []Departure
	var r C.hslabs_result
	run(func() {
		var batch [fightBatch]C.hslabs_departure
		for {
			var count C.int
			r = C.hslabs_take_departures(c.c, &batch[0], fightBatch, &count)
			if r != C.HSLABS_OK {
				return
			}
			for i := range int(count) {
				taken = append(taken, departureOf(&batch[i]))
			}
			if int(count) < fightBatch {
				return
			}
		}
	})
	if err := errorOf(result(r), "", ""); err != nil {
		return taken, err
	}
	return taken, nil
}

// ReadShipStates reads each ship of the client's star as a rebuild follows it, by object id. It returns ErrNoStar when
// the client is in none.
func (c *Client) ReadShipStates() ([]RebuiltShip, error) {
	if c.c == nil {
		return nil, ErrClosed
	}
	var states []C.hslabs_rebuilt_ship
	var r C.hslabs_result
	run(func() {
		var count C.int
		r = C.hslabs_read_ship_states(c.c, nil, 0, &count)
		if r != C.HSLABS_OK || count == 0 {
			return
		}
		states = make([]C.hslabs_rebuilt_ship, int(count))
		r = C.hslabs_read_ship_states(c.c, &states[0], count, &count)
		states = states[:min(int(count), len(states))]
	})
	if err := errorOf(result(r), "", ""); err != nil {
		return nil, err
	}
	ships := make([]RebuiltShip, 0, len(states))
	for i := range states {
		ships = append(ships, rebuiltShipOf(&states[i]))
	}
	return ships, nil
}

// PlayerCorporation reads a player's corporation as the client's star lists it, 0 for none. It returns ErrNotFound for
// a player the star does not list, and ErrNoStar when the client is in none.
func (c *Client) PlayerCorporation(player PlayerID) (int64, error) {
	if c.c == nil {
		return 0, ErrClosed
	}
	var corporation C.int64_t
	var r C.hslabs_result
	run(func() { r = C.hslabs_read_player_corporation(c.c, C.int64_t(player), &corporation) })
	if err := errorOf(result(r), "", ""); err != nil {
		return 0, err
	}
	return int64(corporation), nil
}

func departureOf(d *C.hslabs_departure) Departure {
	return Departure{
		Ship: ObjectID(d.ship), Owner: PlayerID(d.owner), Type: C.GoString(&d._type[0]), Level: int(d.level),
		Drone: d.drone != 0, LastDamager: PlayerID(d.last_damager), How: DepartureKind(d.how),
	}
}
