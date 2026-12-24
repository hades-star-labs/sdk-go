package hslabs

// #include <stdlib.h>
// #include <hslabs.h>
import "C"

import (
	"errors"
	"unsafe"
)

// RecordedKind is what a message is, as far as rebuilding a star needs it.
type RecordedKind int

// The messages a rebuild reads.
const (
	RecordedUnreadable      RecordedKind = C.HSLABS_RECORDED_UNREADABLE       // too short, or cut short
	RecordedUnknown         RecordedKind = C.HSLABS_RECORDED_UNKNOWN          // of a type the game does not make
	RecordedOther           RecordedKind = C.HSLABS_RECORDED_OTHER            // a message a rebuild does not use
	RecordedStarData        RecordedKind = C.HSLABS_RECORDED_STAR_DATA        // a star's snapshot, as the client gets it on arriving
	RecordedPlayerUpdate    RecordedKind = C.HSLABS_RECORDED_PLAYER_UPDATE    // the player's whole record
	RecordedScheduledOrders RecordedKind = C.HSLABS_RECORDED_SCHEDULED_ORDERS // orders the server confirmed for a star's ticks
	RecordedHeldOrders      RecordedKind = C.HSLABS_RECORDED_HELD_ORDERS      // the orders a corporation holds for a White Star's later ticks
	RecordedClientTurn      RecordedKind = C.HSLABS_RECORDED_CLIENT_TURN      // the client's checksum of a star at a tick, which it sends
	RecordedCheckpoint      RecordedKind = C.HSLABS_RECORDED_CHECKPOINT       // the server's checkpoint of a star at a tick
)

// RecordedMessage is what a message says, as far as a rebuild needs it.
type RecordedMessage struct {
	Kind               RecordedKind
	Type               int      // its type, the bytes' first two; -1 for fewer than two bytes
	Name               string   // its class; "unknown" for a type the game does not make
	Star               StarID   // star data, scheduled orders, a client turn, a checkpoint: the star
	Player             PlayerID // a player update: the player
	Subtick            int      // star data: the tick it starts at; a client turn, a checkpoint: the tick
	Checksum           int      // a client turn: the client's checksum
	Orders             int      // star data, scheduled orders, held orders: how many orders it carries
	FastForwardSeconds int      // star data: the seconds the client fast-forwards the star on arriving
}

// cBytes gives a C view of b for the length of a call.
func cBytes(b []byte) (*C.uint8_t, C.int) {
	if len(b) == 0 {
		return nil, 0
	}
	return (*C.uint8_t)(unsafe.Pointer(&b[0])), C.int(len(b))
}

// ReadRecordedMessage says what a message's bytes (its type then its body, as the message listener gives them) are.
// It needs the runtime started (Start).
func ReadRecordedMessage(b []byte) (RecordedMessage, error) {
	var m C.hslabs_recorded_message
	var r C.hslabs_result
	run(func() {
		data, size := cBytes(b)
		r = C.hslabs_read_recorded_message(data, size, &m)
	})
	if r != C.HSLABS_OK {
		return RecordedMessage{}, errors.New("hslabs: the message could not be read")
	}
	return RecordedMessage{
		Kind: RecordedKind(m.kind), Type: int(m._type), Name: C.GoString(&m.name[0]), Star: StarID(m.star),
		Player: PlayerID(m.player), Subtick: int(m.subtick), Checksum: int(m.checksum), Orders: int(m.orders),
		FastForwardSeconds: int(m.fast_forward_seconds),
	}, nil
}

// RebuiltStar is a star set up from its snapshot message and played on by the game's own logic in the process,
// offline: nothing reaches a server, and no client need be open. Close it when done.
type RebuiltStar struct{ c *C.hslabs_rebuilt_star }

// RebuiltOrder is an order a rebuilt star was to run at its next tick.
type RebuiltOrder struct {
	Subtick int
	Class   string    // such as "LogicCommandActivateModule"
	Player  PlayerID  // whose it is
	Ship    *ObjectID // the ship it names; nil for none
	Module  string    // the type of the ship's module it names; "" for none
	Runs    bool      // whether the star takes it, checked now
}

// RebuiltShip is a ship as a rebuilt star has it now.
type RebuiltShip struct {
	ID                   ObjectID
	Owner                PlayerID // 0 for Cerberus
	Type                 string   // its data name, such as "Battleship"
	Level                int      // ShipUpgradeLevel, from 0
	HP, MaxHP            int
	LastDamagedBy        PlayerID // 0 for none
	Jumping              bool     // a jump under way
	DestroyedPendingJump bool     // destroyed, and jumping home as the game sends some destroyed ships
	Drone                bool
	DroneLifetimeTicks   int // for a drone: the ticks it has left
}

// LoadRebuiltStar sets up the star a star data message's bytes give, as the client sets it up on arriving,
// fast-forward included. It needs the runtime started (Start). It returns a *RefusedError for bytes that are not a
// readable star data message.
func LoadRebuiltStar(starData []byte) (*RebuiltStar, error) {
	return loadRebuiltStarWith(starData, false)
}

// LoadRebuiltStarRecordingFastForward is LoadRebuiltStar, recording the fast-forward of the star's time away as the
// load makes it, read for no player: FastForwardOnLoad gives it.
func LoadRebuiltStarRecordingFastForward(starData []byte) (*RebuiltStar, error) {
	return loadRebuiltStarWith(starData, true)
}

func loadRebuiltStarWith(starData []byte, recordFastForward bool) (*RebuiltStar, error) {
	var star *C.hslabs_rebuilt_star
	var r C.hslabs_result
	run(func() {
		data, size := cBytes(starData)
		if recordFastForward {
			r = C.hslabs_load_rebuilt_star_recording_fast_forward(data, size, &star)
		} else {
			r = C.hslabs_load_rebuilt_star(data, size, &star)
		}
	})
	switch r {
	case C.HSLABS_OK:
		return &RebuiltStar{star}, nil
	case C.HSLABS_REFUSED:
		return nil, &RefusedError{Reason: "not a readable message of a star's snapshot"}
	default:
		return nil, errors.New("hslabs: the star could not be set up")
	}
}

// Close frees the star.
func (s *RebuiltStar) Close() {
	if s.c == nil {
		return
	}
	run(func() { C.hslabs_free_rebuilt_star(s.c) })
	s.c = nil
}

// ID is the star.
func (s *RebuiltStar) ID() StarID {
	var id C.int64_t
	run(func() { id = C.hslabs_rebuilt_star_id(s.c) })
	return StarID(id)
}

// Subtick is the tick the star is at.
func (s *RebuiltStar) Subtick() int {
	var tick C.int
	run(func() { tick = C.hslabs_rebuilt_star_subtick(s.c) })
	return int(tick)
}

// Checksum is the client's checksum of the star now.
func (s *RebuiltStar) Checksum() int {
	var sum C.int
	run(func() { sum = C.hslabs_rebuilt_star_checksum(s.c) })
	return int(sum)
}

// TicksPerSecond is the game's ticks a second. It needs the runtime started.
func TicksPerSecond() int {
	var n C.int
	run(func() { n = C.hslabs_ticks_per_second() })
	return int(n)
}

// Schedule schedules the orders a scheduled orders message for the star holds, those for ticks it has passed left
// out, as the server ran them before the snapshot; it gives how many and the last tick one is for.
func (s *RebuiltStar) Schedule(scheduledOrders []byte) (orders, last int, err error) {
	var n, l C.int
	run(func() {
		data, size := cBytes(scheduledOrders)
		n = C.hslabs_rebuilt_star_schedule(s.c, data, size, &l)
	})
	if n < 0 {
		return 0, 0, &RefusedError{Reason: "not a readable message of scheduled orders"}
	}
	return int(n), int(l), nil
}

// ScheduleHeld schedules a held orders message's orders for the star's later ticks, as the server will run them; it
// gives how many and the last tick one is for.
func (s *RebuiltStar) ScheduleHeld(heldOrders []byte) (orders, last int, err error) {
	var n, l C.int
	run(func() {
		data, size := cBytes(heldOrders)
		n = C.hslabs_rebuilt_star_schedule_held(s.c, data, size, &l)
	})
	if n < 0 {
		return 0, 0, &RefusedError{Reason: "not a readable message of held orders"}
	}
	return int(n), int(l), nil
}

// Due gives the orders Schedule scheduled for the next tick, in the order they came, each checked as the star checks
// it before it runs.
func (s *RebuiltStar) Due() []RebuiltOrder {
	var orders []RebuiltOrder
	run(func() {
		n := int(C.hslabs_rebuilt_star_due(s.c))
		for i := range n {
			var o C.hslabs_rebuilt_order
			if C.hslabs_rebuilt_star_due_order(s.c, C.int(i), &o) != 0 {
				continue
			}
			order := RebuiltOrder{
				Subtick: int(o.subtick), Class: C.GoString(&o.class_name[0]), Player: PlayerID(o.player),
				Module: C.GoString(&o.module[0]), Runs: o.runs != 0,
			}
			if o.ship >= 0 {
				ship := ObjectID(o.ship)
				order.Ship = &ship
			}
			orders = append(orders, order)
		}
	})
	return orders
}

// Tick plays the star on one tick of its own logic.
func (s *RebuiltStar) Tick() error {
	var r C.hslabs_result
	run(func() { r = C.hslabs_rebuilt_star_tick(s.c) })
	if r != C.HSLABS_OK {
		return errors.New("hslabs: the star could not be ticked")
	}
	return nil
}

// Ships gives the ships in the star now, by id.
func (s *RebuiltStar) Ships() []RebuiltShip {
	var ships []RebuiltShip
	run(func() {
		n := int(C.hslabs_rebuilt_star_ships(s.c))
		for i := range n {
			var c C.hslabs_rebuilt_ship
			if C.hslabs_rebuilt_star_ship(s.c, C.int(i), &c) != 0 {
				continue
			}
			ships = append(ships, rebuiltShipOf(&c))
		}
	})
	return ships
}

// PlayerName is the name a player goes by in the star: "Cerberus" for 0, "player <id>" for one it does not name.
func (s *RebuiltStar) PlayerName(player PlayerID) string {
	name := (*C.char)(C.malloc(128))
	defer C.free(unsafe.Pointer(name))
	run(func() { C.hslabs_rebuilt_star_player_name(s.c, C.int64_t(player), name, 128) })
	return C.GoString(name)
}

// Read gives the star in full, for no player.
func (s *RebuiltStar) Read() (*Star, error) {
	var star *Star
	var r C.hslabs_result
	run(func() {
		var view *C.hslabs_star_view
		r = C.hslabs_rebuilt_star_read(s.c, &view)
		if r != C.HSLABS_OK {
			return
		}
		defer C.hslabs_free_star(view)
		star = readStar(view)
	})
	if r != C.HSLABS_OK {
		return nil, errors.New("hslabs: the star could not be read")
	}
	return star, nil
}

// PlayerCorporation is a player's corporation as the star knows it, 0 for none. It returns ErrNotFound for a player
// the star does not list.
func (s *RebuiltStar) PlayerCorporation(player PlayerID) (int64, error) {
	var corporation C.int64_t
	var r C.hslabs_result
	run(func() { r = C.hslabs_rebuilt_star_player_corporation(s.c, C.int64_t(player), &corporation) })
	if err := errorOf(result(r), "", ""); err != nil {
		return 0, err
	}
	return int64(corporation), nil
}

// RecordDepartures records the ships that leave the star while on; TakeDepartures gives them.
func (s *RebuiltStar) RecordDepartures(on bool) {
	run(func() { C.hslabs_rebuilt_star_record_departures(s.c, cbool(on)) })
}

// TakeDepartures gives the ships that left the star since the last take while recorded, in the order they left.
func (s *RebuiltStar) TakeDepartures() ([]Departure, error) {
	var taken []Departure
	var r C.hslabs_result
	run(func() {
		var batch [fightBatch]C.hslabs_departure
		for {
			var count C.int
			r = C.hslabs_rebuilt_star_take_departures(s.c, &batch[0], fightBatch, &count)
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

// ReadHeldOrders reads the orders a recorded held orders message holds, as the answer to AskForHeldOrders gives
// them. It returns a *RefusedError for bytes that are not a readable held orders message.
func ReadHeldOrders(heldOrders []byte) ([]HeldOrder, error) {
	if len(heldOrders) == 0 {
		return nil, &RefusedError{Reason: "not a readable held orders message"}
	}
	bytes := C.CBytes(heldOrders)
	defer C.free(bytes)
	var orders []C.hslabs_held_order
	var count C.int
	var r C.hslabs_result
	run(func() {
		r = C.hslabs_read_recorded_held_orders((*C.uint8_t)(bytes), C.int(len(heldOrders)), nil, 0, &count)
		if r != C.HSLABS_OK || count == 0 {
			return
		}
		orders = make([]C.hslabs_held_order, int(count))
		r = C.hslabs_read_recorded_held_orders((*C.uint8_t)(bytes), C.int(len(heldOrders)), &orders[0], count,
			&count)
		orders = orders[:min(int(count), len(orders))]
	})
	if err := errorOf(result(r), "not a readable held orders message", ""); err != nil {
		return nil, err
	}
	return heldOrdersOf(orders), nil
}

func rebuiltShipOf(c *C.hslabs_rebuilt_ship) RebuiltShip {
	return RebuiltShip{
		ID: ObjectID(c.id), Owner: PlayerID(c.owner), Type: C.GoString(&c._type[0]), Level: int(c.level),
		HP: int(c.hp), MaxHP: int(c.max_hp), LastDamagedBy: PlayerID(c.last_damaged_by),
		Jumping: c.jumping != 0, DestroyedPendingJump: c.destroyed_pending_jump != 0, Drone: c.drone != 0,
		DroneLifetimeTicks: int(c.drone_lifetime_ticks),
	}
}

// FastForwardOnLoad is the fast-forward LoadRebuiltStarRecordingFastForward recorded; its Arrived is zero. It returns
// ErrNotFound for a star loaded otherwise or with no time away.
func (s *RebuiltStar) FastForwardOnLoad() (*FastForward, error) {
	if s.c == nil {
		return nil, ErrClosed
	}
	var kept FastForward
	var r C.hslabs_result
	run(func() {
		var made *C.hslabs_fast_forward
		r = C.hslabs_rebuilt_star_fast_forward(s.c, &made)
		if r != C.HSLABS_OK {
			return
		}
		defer C.hslabs_free_fast_forward(made)
		kept = fastForwardOf(made)
	})
	if err := errorOf(result(r), "", ""); err != nil {
		return nil, err
	}
	return &kept, nil
}

// RecordReplay begins a replay of the star from its tick now, in the replay format of the game's C# capture tool, for
// a rebuild that plays it: localPlayer is the recording account's player, and ourCorporation, when known, its
// corporation, which marks each player as on its side or not in a star it has no ships in. A replay already begun is
// dropped.
func (s *RebuiltStar) RecordReplay(localPlayer PlayerID, ourCorporation *int64) {
	if s.c == nil {
		return
	}
	has, corporation := C.int(0), C.int64_t(0)
	if ourCorporation != nil {
		has, corporation = 1, C.int64_t(*ourCorporation)
	}
	run(func() { C.hslabs_rebuilt_star_record_replay(s.c, C.int64_t(localPlayer), has, corporation) })
}

// SampleReplay takes a frame of the star as it is for the replay begun, once a tick.
func (s *RebuiltStar) SampleReplay() {
	if s.c == nil {
		return
	}
	run(func() { C.hslabs_rebuilt_star_sample_replay(s.c) })
}

// NoteReplayOrder marks in the replay begun an order the server confirmed, before the tick it is for runs: its class
// (such as "LogicCommandActivateModule"), its player, the ship (-1 for none) and the module type ("" for none) it
// names, and whether it ran.
func (s *RebuiltStar) NoteReplayOrder(class string, player PlayerID, ship int, module string, ran bool) {
	if s.c == nil {
		return
	}
	run(func() {
		cClass, cModule := C.CString(class), C.CString(module)
		defer C.free(unsafe.Pointer(cClass))
		defer C.free(unsafe.Pointer(cModule))
		C.hslabs_rebuilt_star_note_replay_order(s.c, cClass, C.int64_t(player), C.int(ship), cModule, cbool(ran))
	})
}

// NoteReplayLoss marks in the replay begun a ship gone, how ("destroyed", "jumped" or "expired"), with the player who
// damaged it last (0 for none).
func (s *RebuiltStar) NoteReplayLoss(ship int, lastDamagedBy PlayerID, how string) {
	if s.c == nil {
		return
	}
	run(func() {
		cHow := C.CString(how)
		defer C.free(unsafe.Pointer(cHow))
		C.hslabs_rebuilt_star_note_replay_loss(s.c, C.int(ship), C.int64_t(lastDamagedBy), cHow)
	})
}

// EndReplay ends the replay begun and gives it. It returns ErrNotFound when none was begun.
func (s *RebuiltStar) EndReplay() (*StarReplay, error) {
	if s.c == nil {
		return nil, ErrClosed
	}
	var replay StarReplay
	var r C.hslabs_result
	run(func() {
		var ended *C.hslabs_replay
		r = C.hslabs_rebuilt_star_end_replay(s.c, &ended)
		if r != C.HSLABS_OK {
			return
		}
		defer C.hslabs_free_replay(ended)
		replay = replayOf(ended)
	})
	if err := errorOf(result(r), "", ""); err != nil {
		return nil, err
	}
	return &replay, nil
}
