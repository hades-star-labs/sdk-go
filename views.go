package hslabs

// #include <hslabs.h>
import "C"

// The views: plain snapshots of what the client knows, copied out of the game at one tick. Keep them, pass them to
// other goroutines, compare them with later ones; reading one sends nothing.

// StarType is a star's kind.
type StarType int

const (
	OtherStar   StarType = -1
	YellowStar  StarType = 0
	RedStar     StarType = 1
	WhiteStar   StarType = 2
	BlueStar    StarType = 3
	QuantumStar StarType = 4 // a corporation's star
)

// Point is a place in a star, in the game's units.
type Point struct{ X, Y int }

// Star is the star the client is in.
type Star struct {
	ID      int64
	Type    StarType
	Owner   int64 // the player who owns it, or 0
	Subtick int   // the star's clock when read
	Ships   []Ship
	Objects []Object
	Sectors []Sector
}

// Sector is one hex of the star's grid, by the game's axial coordinates, the ones the scan and Miner actions take.
type Sector struct {
	Q, R            int
	Center          Point
	Explored        bool // the player has revealed it
	Cerberus        bool // Cerberus holds it
	ScannedBy       int  // the player's scanner revealing it now, or -1
	ScanSecondsLeft int  // when one is: the seconds until it is revealed
}

// Ship is a ship of the star, any player's.
type Ship struct {
	ID                int // its object id in the star, as the actions take it
	Owner             int64
	Type              string // its data name, such as "Transport"
	Level             int
	Drone             bool
	Position          Point
	HP, MaxHP         int
	DockedAt          int // the object it is docked at, or -1
	Travelling        bool
	PreparingToDepart bool
	Route             []Waypoint // with the orders in flight, as the game's move helper predicts it
	Cargo             []Shipment
	Modules           []Module
	Miner             *Miner // for a Miner: what it is doing
}

// Waypoint is a point of a ship's route.
type Waypoint struct {
	Object   int // the object it ends at, or -1 for a point in space
	Position Point
}

// Module is a module fitted to a ship.
type Module struct {
	Type          string // its data name
	Slot          int    // its slot, as ActivateModule takes it
	Level         int    // from 0
	CooldownTicks int
	ActiveTicks   int
	Ready         bool   // the player's own ships: its button can be pressed now
	NotReady      string // why not, in the game's words when it has them
	NotReadyID    string // the game's text id for why not (TID_...), or empty
}

// Miner is what a Miner is doing.
type Miner struct {
	Mining        bool
	MiningSector  *[2]int // the sector (q, r) it mines in, when mining
	TargetField   int     // the asteroid field it last made for, or -1
	HydrogenFP3   int     // aboard, in thousandths
	CapacityFP3   int     // its hold, in thousandths
	Program       [][2]int
	ProgramLength int // how many sectors a program of it takes
}

// Shipment is a shipment or artifact, as the trade and artifact dialogs list it.
type Shipment struct {
	ID                 int // as the shipment and artifact actions take it
	Destination        int // the object it is bound for, or -1 for none (an artifact)
	Reward             int // credits on delivery
	Slots              int // the hold it takes
	Relic              bool
	ArtifactLevel      int   // from 0; -1 for a plain shipment or a relic
	PickupRestrictedTo int64 // 0 for anyone
}

// Object is a planet, moon, station, building or other object of the star that is not a ship.
type Object struct {
	ID        int
	Owner     int64
	Class     string // the game's class, such as "LogicPlanet"
	Type      string // its data name, or empty
	Position  Point
	Shipments []Shipment       // offered there
	Storage   []StoredArtifact // for a building that stores artifacts
	Stores    bool             // a building that stores artifacts
}

// StoredArtifact is an artifact in a building's storage.
type StoredArtifact struct {
	Position int // its place in the storage's list
	Locked   bool
	Artifact Shipment
}

// Player is the player logged in.
type Player struct {
	ID          int64
	HomeStar    int64
	Credits     int
	HydrogenFP3 int // in thousandths
}

func shipmentOf(s *C.hslabs_shipment) Shipment {
	return Shipment{ID: int(s.id), Destination: int(s.destination), Reward: int(s.reward), Slots: int(s.slots),
		Relic: s.relic != 0, ArtifactLevel: int(s.artifact_level), PickupRestrictedTo: int64(s.pickup_restricted_to)}
}

// ReadStar reads the star the client is in: NoStar when it is in none.
func (c *Client) ReadStar() (*Star, Result) {
	var star *Star
	result := Failed
	if err := run(func() {
		var view *C.hslabs_star_view
		result = Result(C.hslabs_read_star(c.c, &view))
		if result != OK {
			return
		}
		defer C.hslabs_free_star(view)
		star = readStar(view)
	}); err != nil {
		return nil, Failed
	}
	return star, result
}

func readStar(view *C.hslabs_star_view) *Star {
	var info C.hslabs_star
	C.hslabs_star_info(view, &info)
	star := &Star{ID: int64(info.id), Type: StarType(info._type), Owner: int64(info.owner), Subtick: int(info.subtick)}
	for i := C.int(0); i < info.ship_count; i++ {
		var s C.hslabs_ship
		if C.hslabs_star_ship(view, i, &s) != 0 {
			continue
		}
		ship := Ship{ID: int(s.id), Owner: int64(s.owner), Type: C.GoString(&s._type[0]), Level: int(s.level),
			Drone: s.drone != 0, Position: Point{int(s.x), int(s.y)}, HP: int(s.hp), MaxHP: int(s.max_hp),
			DockedAt: int(s.docked_at), Travelling: s.travelling != 0, PreparingToDepart: s.preparing_to_depart != 0}
		for j := C.int(0); j < s.waypoint_count; j++ {
			var w C.hslabs_waypoint
			if C.hslabs_star_ship_waypoint(view, i, j, &w) == 0 {
				ship.Route = append(ship.Route, Waypoint{int(w.object), Point{int(w.x), int(w.y)}})
			}
		}
		for j := C.int(0); j < s.cargo_count; j++ {
			var sh C.hslabs_shipment
			if C.hslabs_star_ship_cargo(view, i, j, &sh) == 0 {
				ship.Cargo = append(ship.Cargo, shipmentOf(&sh))
			}
		}
		for j := C.int(0); j < s.module_count; j++ {
			var m C.hslabs_module
			if C.hslabs_star_ship_module(view, i, j, &m) == 0 {
				ship.Modules = append(ship.Modules, Module{Type: C.GoString(&m._type[0]), Slot: int(m.slot),
					Level: int(m.level), CooldownTicks: int(m.cooldown_ticks), ActiveTicks: int(m.active_ticks),
					Ready: m.ready != 0, NotReady: C.GoString(&m.not_ready[0]), NotReadyID: C.GoString(&m.not_ready_id[0])})
			}
		}
		var mi C.hslabs_miner
		if s.miner != 0 && C.hslabs_star_ship_miner(view, i, &mi) == 0 {
			miner := &Miner{Mining: mi.mining != 0, TargetField: int(mi.target_field), HydrogenFP3: int(mi.hydrogen_fp3),
				CapacityFP3: int(mi.capacity_fp3), ProgramLength: int(mi.program_length)}
			if miner.Mining {
				miner.MiningSector = &[2]int{int(mi.mining_q), int(mi.mining_r)}
			}
			for j := C.int(0); j < mi.program_count; j++ {
				var q, r C.int
				if C.hslabs_star_ship_program(view, i, j, &q, &r) == 0 {
					miner.Program = append(miner.Program, [2]int{int(q), int(r)})
				}
			}
			ship.Miner = miner
		}
		star.Ships = append(star.Ships, ship)
	}
	for i := C.int(0); i < info.object_count; i++ {
		var o C.hslabs_object
		if C.hslabs_star_object(view, i, &o) != 0 {
			continue
		}
		object := Object{ID: int(o.id), Owner: int64(o.owner), Class: C.GoString(&o.object_class[0]),
			Type: C.GoString(&o._type[0]), Position: Point{int(o.x), int(o.y)}, Stores: o.stores_artifacts != 0}
		for j := C.int(0); j < o.shipment_count; j++ {
			var sh C.hslabs_shipment
			if C.hslabs_star_object_shipment(view, i, j, &sh) == 0 {
				object.Shipments = append(object.Shipments, shipmentOf(&sh))
			}
		}
		for j := C.int(0); j < o.stored_count; j++ {
			var st C.hslabs_stored_artifact
			if C.hslabs_star_object_stored(view, i, j, &st) == 0 {
				object.Storage = append(object.Storage, StoredArtifact{Position: int(st.position),
					Locked: st.locked != 0, Artifact: shipmentOf(&st.artifact)})
			}
		}
		star.Objects = append(star.Objects, object)
	}
	for i := C.int(0); i < info.sector_count; i++ {
		var s C.hslabs_sector
		if C.hslabs_star_sector(view, i, &s) == 0 {
			star.Sectors = append(star.Sectors, Sector{Q: int(s.q), R: int(s.r), Center: Point{int(s.x), int(s.y)},
				Explored: s.explored != 0, Cerberus: s.cerberus != 0, ScannedBy: int(s.scanned_by),
				ScanSecondsLeft: int(s.scan_seconds_left)})
		}
	}
	return star
}

// ReadPlayer reads the player logged in: NoStar when the client is in no star.
func (c *Client) ReadPlayer() (*Player, Result) {
	var p C.hslabs_player
	result := Failed
	if err := run(func() { result = Result(C.hslabs_read_player(c.c, &p)) }); err != nil || result != OK {
		return nil, result
	}
	return &Player{ID: int64(p.id), HomeStar: int64(p.home_star), Credits: int(p.credits),
		HydrogenFP3: int(p.hydrogen_fp3)}, OK
}

// QuantumStarJumpCost is what a jump to the corporation's Quantum Star costs the ship, in whole hydrogen, for a player
// of the given Red Star level (1 + their highest Red Star), or -1 for no such ship.
func (c *Client) QuantumStarJumpCost(ship, redStarLevel int) int {
	cost := C.int(-1)
	_ = run(func() { cost = C.hslabs_quantum_star_jump_cost(c.c, C.int(ship), C.int(redStarLevel)) })
	return int(cost)
}
