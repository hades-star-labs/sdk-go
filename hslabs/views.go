package hslabs

// #include <hslabs.h>
import "C"

// The views: plain snapshots of what the client knows, copied out of the game at one tick. Keep them, pass them to
// other goroutines, compare them with later ones; reading one sends nothing.

// StarType is a star's kind.
type StarType int

// The kinds of star.
const (
	OtherStar   StarType = -1
	YellowStar  StarType = 0
	RedStar     StarType = 1
	WhiteStar   StarType = 2
	BlueStar    StarType = 3
	QuantumStar StarType = 4 // a corporation's star
)

// Star is the star the client is in.
type Star struct {
	ID      StarID
	Type    StarType
	Owner   PlayerID // the player who owns it, or 0
	Subtick int      // the star's clock when read
	Ships   []Ship
	Objects []Object
	Sectors []Sector
	// Counter is the star's generation counter: a scan reveals its sector from the value it has when the scan ends,
	// and the star's events move it on.
	Counter int
	Anomaly *Anomaly // the Blue Star anomaly of a Yellow Star that has one; nil otherwise
}

// Anomaly is the Blue Star anomaly of a Yellow Star.
type Anomaly struct {
	ID       ObjectID
	Position Point
	Sector   *Hex // the sector it is in: the grid's cell nearest it; nil when there is none
}

// SectorData is what a revealed sector is: its row of the game's sector table.
type SectorData struct {
	Index           int      // its row
	Name            string   // the row's name, such as "SL4_1"
	PlanetTypes     []string // the planets it holds, by data name, such as "gas_lv2"
	Bases           int      // the Cerberus bases it holds
	BlueStarAnomaly bool     // it holds the Blue Star anomaly
}

// Sector is one hex of the star's grid, the hexes the scan and Miner orders take.
type Sector struct {
	Hex             Hex
	Center          Point
	Explored        bool        // the player has revealed it
	Cerberus        bool        // Cerberus holds it
	ScannedBy       ObjectID    // the player's scanner revealing it now, or None
	ScanSecondsLeft int         // when one is: the seconds until it is revealed
	Data            *SectorData // once revealed: what it is; nil before
	// PlanetsAndMoons, AsteroidFields and Buildings are the ids of what the sector holds, in the game's order.
	PlanetsAndMoons []ObjectID
	AsteroidFields  []ObjectID
	Buildings       []ObjectID
}

// Ship is a ship of the star, any player's.
type Ship struct {
	ID                ObjectID
	Owner             PlayerID
	Type              string // its data name, such as "Transport"
	Level             int
	Drone             bool
	Position          Point
	HP, MaxHP         int
	DockedAt          ObjectID // the object it is docked at, or None
	Travelling        bool
	PreparingToDepart bool
	Route             []Waypoint // with the orders in flight, as the game's move helper predicts it
	Cargo             []Shipment
	Modules           []Module
	Miner             *Miner // for a Miner: what it is doing; nil for other ships
	// Wears is, for the player's own ships, the saved designs it wears module for module (the game's own check), as
	// design indexes.
	Wears []int
}

// Waypoint is a point of a ship's route.
type Waypoint struct {
	Object   ObjectID // the object it ends at, or None for a point in space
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
	MiningSector  Hex      // the sector it mines in, when Mining
	TargetField   ObjectID // the asteroid field it last made for, or None
	HydrogenFP3   int      // aboard, in thousandths
	CapacityFP3   int      // its hold, in thousandths
	Program       []Hex
	ProgramLength int // how many sectors a program of it takes
}

// Shipment is a shipment or artifact, as the trade and artifact dialogs list it.
type Shipment struct {
	ID                 ShipmentID
	Destination        ObjectID // the object it is bound for, or None (an artifact)
	Reward             int      // credits on delivery
	Slots              int      // the hold it takes
	Relic              bool
	ArtifactLevel      int      // from 0; -1 for a plain shipment or a relic
	PickupRestrictedTo PlayerID // 0 for anyone
}

// Object is a planet, moon, station, building or other object of the star that is not a ship.
type Object struct {
	ID        ObjectID
	Owner     PlayerID
	Class     string // the game's class, such as "LogicPlanet"
	Type      string // its data name, or empty
	Position  Point
	Shipments []Shipment       // offered there
	Storage   []StoredArtifact // for a building that stores artifacts
	Stores    bool             // a building that stores artifacts
	// UnderConstruction is a building being built or upgraded.
	UnderConstruction bool
	Lane              *Lane          // for a warp lane hub: its lane; nil for other objects
	Research          []ResearchSlot // for a research station: its slots
	ResearchStation   bool           // a research station
	Sector            *Hex           // the sector it is in: the grid's cell nearest it; nil when there is none
}

// Lane is a warp lane hub's lane.
type Lane struct {
	LinkedTo     ObjectID // the hub it is linked to, or None
	LastLinkedTo ObjectID // the hub it was last linked to, or None
	// ActivationTicksLeft is, while its link is active, the ticks it stays so; negative once it has lapsed or before
	// it was ever active.
	ActivationTicksLeft int
}

// Active reports whether the lane's link is active now.
func (l Lane) Active() bool { return l.ActivationTicksLeft > 0 }

// ResearchSlot is a slot of a research station.
type ResearchSlot struct {
	Slot           int       // its place, as the research orders take it
	Artifact       *Shipment // the artifact in it, or nil
	TicksLeft      int       // the ticks its research takes still
	UnderResearch  bool
	ReadyToCollect bool
}

// Design is one of the player's saved designs, as the replace loadout list offers it.
type Design struct {
	Index    int    // its place in the player's design library, as RefitFromDesign takes it
	Name     string // the name the player gave it, as saved
	ShipType string // the ship's data name it is for, such as "Miner"
	Modules  []DesignModule
}

// DesignModule is a module of a saved design.
type DesignModule struct {
	Slot        int    // the ship's slot it goes in
	Type        string // the module's data name
	QuantumType int    // the game's quantum type of the module
}

// StoredArtifact is an artifact in a building's storage.
type StoredArtifact struct {
	Position int // its place in the storage's list
	Locked   bool
	Artifact Shipment
}

// Player is the player logged in.
type Player struct {
	ID          PlayerID
	HomeStar    StarID
	Credits     int
	HydrogenFP3 int // in thousandths
}

func shipmentOf(s *C.hslabs_shipment) Shipment {
	return Shipment{
		ID: ShipmentID(s.id), Destination: ObjectID(s.destination), Reward: int(s.reward),
		Slots: int(s.slots), Relic: s.relic != 0, ArtifactLevel: int(s.artifact_level),
		PickupRestrictedTo: PlayerID(s.pickup_restricted_to),
	}
}

// ReadStar reads the star the client is in. It returns ErrNoStar when the client is in none.
func (c *Client) ReadStar() (*Star, error) {
	if c.c == nil {
		return nil, ErrClosed
	}
	var star *Star
	var r C.hslabs_result
	run(func() {
		var view *C.hslabs_star_view
		r = C.hslabs_read_star(c.c, &view)
		if r != C.HSLABS_OK {
			return
		}
		defer C.hslabs_free_star(view)
		star = readStar(view)
	})
	if err := errorOf(result(r), "", ""); err != nil {
		return nil, err
	}
	return star, nil
}

func readStar(view *C.hslabs_star_view) *Star {
	var info C.hslabs_star
	C.hslabs_star_info(view, &info)
	star := &Star{
		ID: StarID(info.id), Type: StarType(info._type), Owner: PlayerID(info.owner),
		Subtick: int(info.subtick), Counter: int(info.counter),
	}
	if info.has_anomaly != 0 {
		star.Anomaly = &Anomaly{ID: ObjectID(info.anomaly_id), Position: Point{int(info.anomaly_x), int(info.anomaly_y)}}
		if info.anomaly_in_sector != 0 {
			star.Anomaly.Sector = &Hex{int(info.anomaly_q), int(info.anomaly_r)}
		}
	}
	for i := C.int(0); i < info.ship_count; i++ {
		var s C.hslabs_ship
		if C.hslabs_star_ship(view, i, &s) != 0 {
			continue
		}
		star.Ships = append(star.Ships, readShip(view, i, &s))
	}
	for i := C.int(0); i < info.object_count; i++ {
		var o C.hslabs_object
		if C.hslabs_star_object(view, i, &o) != 0 {
			continue
		}
		object := Object{
			ID: ObjectID(o.id), Owner: PlayerID(o.owner), Class: C.GoString(&o.object_class[0]),
			Type: C.GoString(&o._type[0]), Position: Point{int(o.x), int(o.y)}, Stores: o.stores_artifacts != 0,
		}
		for j := C.int(0); j < o.shipment_count; j++ {
			var sh C.hslabs_shipment
			if C.hslabs_star_object_shipment(view, i, j, &sh) == 0 {
				object.Shipments = append(object.Shipments, shipmentOf(&sh))
			}
		}
		if o.warp_lane != 0 {
			object.Lane = &Lane{
				LinkedTo: ObjectID(o.lane_linked_to), LastLinkedTo: ObjectID(o.lane_last_linked_to),
				ActivationTicksLeft: int(o.lane_activation_ticks),
			}
		}
		if o.in_sector != 0 {
			object.Sector = &Hex{int(o.sector_q), int(o.sector_r)}
		}
		object.UnderConstruction = o.under_construction != 0
		object.ResearchStation = o.research_station != 0
		for j := C.int(0); j < o.research_count; j++ {
			var rs C.hslabs_research_slot
			if C.hslabs_star_object_research(view, i, j, &rs) != 0 {
				continue
			}
			slot := ResearchSlot{
				Slot: int(rs.slot), TicksLeft: int(rs.ticks_left), UnderResearch: rs.under_research != 0,
				ReadyToCollect: rs.ready_to_collect != 0,
			}
			if rs.has_artifact != 0 {
				artifact := shipmentOf(&rs.artifact)
				slot.Artifact = &artifact
			}
			object.Research = append(object.Research, slot)
		}
		for j := C.int(0); j < o.stored_count; j++ {
			var st C.hslabs_stored_artifact
			if C.hslabs_star_object_stored(view, i, j, &st) == 0 {
				object.Storage = append(object.Storage, StoredArtifact{
					Position: int(st.position),
					Locked:   st.locked != 0, Artifact: shipmentOf(&st.artifact),
				})
			}
		}
		star.Objects = append(star.Objects, object)
	}
	for i := C.int(0); i < info.sector_count; i++ {
		var s C.hslabs_sector
		if C.hslabs_star_sector(view, i, &s) == 0 {
			star.Sectors = append(star.Sectors, readSector(view, i, &s))
		}
	}
	return star
}

func readSector(view *C.hslabs_star_view, i C.int, s *C.hslabs_sector) Sector {
	sector := Sector{
		Hex: Hex{int(s.q), int(s.r)}, Center: Point{int(s.x), int(s.y)},
		Explored: s.explored != 0, Cerberus: s.cerberus != 0, ScannedBy: ObjectID(s.scanned_by),
		ScanSecondsLeft: int(s.scan_seconds_left),
	}
	if s.has_data != 0 {
		data := &SectorData{
			Index: int(s.data_index), Name: C.GoString(&s.data_name[0]), Bases: int(s.bases),
			BlueStarAnomaly: s.blue_star_anomaly != 0,
		}
		var name [64]C.char
		for j := C.int(0); j < s.planet_type_count; j++ {
			if C.hslabs_star_sector_planet_type(view, i, j, &name[0], C.int(len(name))) == 0 {
				data.PlanetTypes = append(data.PlanetTypes, C.GoString(&name[0]))
			}
		}
		sector.Data = data
	}
	ids := func(count C.int, read func(C.int, *C.int) C.int) []ObjectID {
		var found []ObjectID
		for j := C.int(0); j < count; j++ {
			var id C.int
			if read(j, &id) == 0 {
				found = append(found, ObjectID(id))
			}
		}
		return found
	}
	sector.PlanetsAndMoons = ids(s.body_count, func(j C.int, id *C.int) C.int {
		return C.hslabs_star_sector_body(view, i, j, id)
	})
	sector.AsteroidFields = ids(s.field_count, func(j C.int, id *C.int) C.int {
		return C.hslabs_star_sector_field(view, i, j, id)
	})
	sector.Buildings = ids(s.building_count, func(j C.int, id *C.int) C.int {
		return C.hslabs_star_sector_building(view, i, j, id)
	})
	return sector
}

func readShip(view *C.hslabs_star_view, i C.int, s *C.hslabs_ship) Ship {
	ship := Ship{
		ID: ObjectID(s.id), Owner: PlayerID(s.owner), Type: C.GoString(&s._type[0]), Level: int(s.level),
		Drone: s.drone != 0, Position: Point{int(s.x), int(s.y)}, HP: int(s.hp), MaxHP: int(s.max_hp),
		DockedAt: ObjectID(s.docked_at), Travelling: s.travelling != 0, PreparingToDepart: s.preparing_to_depart != 0,
	}
	for j := C.int(0); j < s.waypoint_count; j++ {
		var w C.hslabs_waypoint
		if C.hslabs_star_ship_waypoint(view, i, j, &w) == 0 {
			ship.Route = append(ship.Route, Waypoint{ObjectID(w.object), Point{int(w.x), int(w.y)}})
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
			ship.Modules = append(ship.Modules, Module{
				Type: C.GoString(&m._type[0]), Slot: int(m.slot),
				Level: int(m.level), CooldownTicks: int(m.cooldown_ticks), ActiveTicks: int(m.active_ticks),
				Ready: m.ready != 0, NotReady: C.GoString(&m.not_ready[0]), NotReadyID: C.GoString(&m.not_ready_id[0]),
			})
		}
	}
	for j := C.int(0); j < s.wears_count; j++ {
		var design C.int
		if C.hslabs_star_ship_wears(view, i, j, &design) == 0 {
			ship.Wears = append(ship.Wears, int(design))
		}
	}
	var mi C.hslabs_miner
	if s.miner != 0 && C.hslabs_star_ship_miner(view, i, &mi) == 0 {
		miner := &Miner{
			Mining: mi.mining != 0, TargetField: ObjectID(mi.target_field),
			HydrogenFP3: int(mi.hydrogen_fp3), CapacityFP3: int(mi.capacity_fp3), ProgramLength: int(mi.program_length),
		}
		if miner.Mining {
			miner.MiningSector = Hex{int(mi.mining_q), int(mi.mining_r)}
		}
		for j := C.int(0); j < mi.program_count; j++ {
			var q, r C.int
			if C.hslabs_star_ship_program(view, i, j, &q, &r) == 0 {
				miner.Program = append(miner.Program, Hex{int(q), int(r)})
			}
		}
		ship.Miner = miner
	}
	return ship
}

// ReadPlayer reads the player logged in. It returns ErrNoStar when the client is in no star.
func (c *Client) ReadPlayer() (*Player, error) {
	if c.c == nil {
		return nil, ErrClosed
	}
	var p C.hslabs_player
	var r C.hslabs_result
	run(func() { r = C.hslabs_read_player(c.c, &p) })
	if err := errorOf(result(r), "", ""); err != nil {
		return nil, err
	}
	return &Player{
		ID: PlayerID(p.id), HomeStar: StarID(p.home_star), Credits: int(p.credits),
		HydrogenFP3: int(p.hydrogen_fp3),
	}, nil
}

// ReadDesigns reads the player's saved designs, in the library's order. It returns ErrNoStar when the client is in
// no star.
func (c *Client) ReadDesigns() ([]Design, error) {
	if c.c == nil {
		return nil, ErrClosed
	}
	var designs []Design
	var r C.hslabs_result
	run(func() {
		var view *C.hslabs_designs_view
		r = C.hslabs_read_designs(c.c, &view)
		if r != C.HSLABS_OK {
			return
		}
		defer C.hslabs_free_designs(view)
		n := C.hslabs_designs_count(view)
		designs = make([]Design, 0, int(n))
		for i := C.int(0); i < n; i++ {
			var d C.hslabs_design
			if C.hslabs_designs_design(view, i, &d) != 0 {
				continue
			}
			design := Design{Index: int(d.index), Name: C.GoString(&d.name[0]), ShipType: C.GoString(&d.ship_type[0])}
			for j := C.int(0); j < d.module_count; j++ {
				var m C.hslabs_design_module
				if C.hslabs_designs_module(view, i, j, &m) == 0 {
					design.Modules = append(design.Modules, DesignModule{
						Slot: int(m.slot), Type: C.GoString(&m._type[0]),
						QuantumType: int(m.quantum_type),
					})
				}
			}
			designs = append(designs, design)
		}
	})
	if err := errorOf(result(r), "", ""); err != nil {
		return nil, err
	}
	return designs, nil
}

// Designs gives the player's saved designs the replace loadout list offers for the ship, as indexes in the player's
// design library, for RefitFromDesign.
func (c *Client) Designs(ship ObjectID) ([]int, error) {
	if c.c == nil {
		return nil, ErrClosed
	}
	var designs [64]C.int
	var n C.int
	run(func() { n = C.hslabs_designs_for_ship(c.c, C.int(ship), &designs[0], C.int(len(designs))) })
	if n < 0 {
		return nil, ErrClosed
	}
	out := make([]int, 0, min(int(n), len(designs)))
	for i := 0; i < int(n) && i < len(designs); i++ {
		out = append(out, int(designs[i]))
	}
	return out, nil
}

// QuantumStarJumpCost is what a jump to the corporation's Quantum Star costs the ship, in whole hydrogen, for a
// player of the given Red Star level (1 + their highest Red Star). It returns ErrNotFound for no such ship.
func (c *Client) QuantumStarJumpCost(ship ObjectID, redStarLevel int) (int, error) {
	if c.c == nil {
		return 0, ErrClosed
	}
	var cost C.int
	run(func() { cost = C.hslabs_quantum_star_jump_cost(c.c, C.int(ship), C.int(redStarLevel)) })
	if cost < 0 {
		return 0, ErrNotFound
	}
	return int(cost), nil
}
