package hslabs

// #include <hslabs.h>
import "C"

import "time"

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
	// PlayersWithAccess are the players who may enter the star, in the game's order.
	PlayersWithAccess []PlayerID
	Players           []PlayerInfo     // the players in it now
	Quantum           *QuantumStarData // for a Quantum Star: its own data; nil for other stars
	Log               []LogEntry       // the star's log, oldest first
	// RedStarScannerLevel is the level of the owner's Red Star scanner, from 1; 0 without one.
	RedStarScannerLevel int
	// Name is the star's own name, as the HUD's star panel shows it; empty when it has none.
	Name string
}

// PlayerInfo is a player as a star names them.
type PlayerInfo struct {
	ID   PlayerID
	Name string
	// RedStarLevel is 1 + their highest Red Star as the star knows it, or 0 when it does not.
	RedStarLevel int
}

// QuantumStarData is a Quantum Star's own data.
type QuantumStarData struct {
	Level                 int
	Alliance              int64 // the corporation it is
	TicksToReveal         int
	TicksToConceal        int
	DaysPerReveal         int
	HoursRushed           int
	Supernova             int
	LastTotalHydrogen     int64 // the last flare-up's hydrogen
	LastCollectedHydrogen int64 // and what of it was collected
	ShipmentMultiplierFP  int
	ShipmentsCollected    int // on the last flare-up
	BasesDestroyed        int
	ShowIcePlanet         bool // on the next flare-up
	Gates                 []QuantumGate
}

// QuantumGate is a gate of a Quantum Star, a corporation member's way in.
type QuantumGate struct {
	Object ObjectID
	Member *PlayerInfo // nil for a free slot
	Boosts bool        // quantum boosts are on during a flare-up
}

// LogEntry is an entry of a star's log.
type LogEntry struct {
	Type     string // by the game's name
	Time     int
	Player   *PlayerInfo
	PlayerID PlayerID // the entry's older player id, for an entry with no Player
	Player2  *PlayerInfo
	Object   ObjectID
	Data     int
	Position Point
	Channel  int
}

// Transfer is a building's artifact transfer, as a Quantum Star's gates have.
type Transfer struct {
	HydrogenDeposit int
	Auto            bool
}

// ArtifactBoost is a planet's artifact boost, as the Quantum Star's Ice Planet has: the most it boosts and how many
// it has.
type ArtifactBoost struct {
	Max     int
	Boosted int
}

// CerberusBase is a Cerberus base's hull and shield now, and the player it can be hurt by.
type CerberusBase struct {
	HP           int
	Shield       int
	VulnerableTo *PlayerInfo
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
	Scannable       bool        // hidden, but next to one of the player's idle scanners, which could reveal it
	NextFieldTicks  int         // the ticks until an asteroid field next grows back in it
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
	WhiteStarOnly     bool // for White Stars only, or docked at the White Star Scanner
	Position          Point
	HP, MaxHP         int
	DockedAt          ObjectID // the object it is docked at, or None
	Travelling        bool
	PreparingToDepart bool
	Route             []Waypoint // with the orders in flight, as the game's move helper predicts it
	Cargo             []Shipment
	Modules           []Module
	Miner             *Miner         // for a Miner: what it is doing; nil for other ships
	HoldUsed          int            // the shipment slots its cargo takes
	HoldSize          int            // the shipment slots it has
	ShipmentDrone     *ShipmentDrone // for a Shipment Drone; nil for other ships
	// Wears is, for the player's own ships, the saved designs it wears module for module (the game's own check), as
	// design indexes.
	Wears []int
	// SlotTypes is the type of each of its module slots, empty ones included, in slot order (a ModuleSlotType: the
	// numbering Module.Slot counts).
	SlotTypes []int
	// Refittable reports whether a saved design can be put on it here now, as the ship screen offers its refit:
	// refits allowed, a Yellow Star, its owner's ship, no jump pending, not a corporation flagship.
	Refittable bool
	// HydrogenPer5000 is the hydrogen it uses per 5000 of distance, in thousandths, as a move is costed; 0 for a ship
	// that is not a capital ship.
	HydrogenPer5000 int
	// RushDiscount is the hydrogen discount its Rush module gives a move in a Yellow Star, in percent; 0 with no Rush.
	RushDiscount int
	DroneBay     *DroneBay // for a ship with a Shipment Drone module; nil for others
	DroneRoot    *Point    // for a Shipment Drone: where it was launched from; nil for other ships
}

// DroneBay is a ship's Shipment Drone module (the first of its modules that launches one) and the drone it would
// launch.
type DroneBay struct {
	Slot int // the module's slot, as ActivateModuleOn takes it
	// Hold is the hold of the drone it launches in this star: the spawned ship's job capacity at the module's level;
	// 0 when it spawns no ship here.
	Hold           int
	LaunchHydrogen int // a launch's hydrogen, whole
	// PayoutPercent is, for the player's own ships, the bonus the drone adds to each shipment it delivers, in percent,
	// as the launch sets it from the module, the Shipment Computer and the drone's Trade Burst; nil when the player
	// lacks either of those.
	PayoutPercent *int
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
	SpeedsMining  bool   // a Mining slot's module that speeds mining, such as Mining Boost
	Unlocked      bool   // the player's own ships: the player has unlocked the module
	LaunchesDrone bool   // it launches a Shipment Drone
	NeedsTarget   bool   // its button asks for a target first, an object picked on the map
}

// Miner is what a Miner is doing.
type Miner struct {
	Mining        bool
	MiningSector  *Hex     // the sector it mines in, when Mining and the game names one; nil otherwise
	TargetField   ObjectID // the asteroid field it last made for, or None
	HydrogenFP3   int      // aboard, in thousandths
	CapacityFP3   int      // its hold, in thousandths
	Program       []Hex
	ProgramLength int // how many sectors a program of it takes
	// WaitingForStorage: docked after unloading, waiting for the server's word on the hydrogen storage before it takes
	// up its program again.
	WaitingForStorage bool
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
	ResourceType       int      // what its reward is paid in, 0 for credits
	PaidCrystal        bool     // paid in crystals
	EverBoosted        bool     // an artifact boost was ever applied to it
	// For an artifact: the module slot type its research gives, by value (-1 for none) and name, the credits its
	// research pays and the time it takes.
	ArtifactSlotType        int
	ArtifactSlotTypeName    string
	ArtifactCreditReward    int
	ArtifactResearchSeconds int
	ArtifactYield           int      // an artifact's yield bonus
	QuantumArtifact         bool     // a quantum artifact
	QuantumBoosted          bool     // a quantum boost was ever applied to it
	QuantumCredits          int      // the Quantum Credits it pays
	Origin                  PlayerID // the player it came from, or 0
}

// ShipmentDrone is what a Shipment Drone carries and the time it has left.
type ShipmentDrone struct {
	Hydrogen    int
	SecondsLeft int
}

// Construction is a building's work under way.
type Construction struct {
	SecondsLeft  int
	SecondsInAll int
}

// Scanner is a building's sector scanner.
type Scanner struct {
	Target      *Hex // while it scans: the sector it reveals; nil when idle
	TicksLeft   int  // while it scans: the ticks until the sector is revealed; -1 when idle
	SecondsLeft int  // the same in whole seconds
	ScanSeconds int  // the time a scan takes at the building's level
}

// Moon is a moon and its orbit round its planet: its angle, in whole degrees, moves 359 a period, and it sits at the
// centre plus the radius at that angle, anticlockwise.
type Moon struct {
	Size          int
	Planet        ObjectID // the planet it orbits
	Center        Point
	Radius        int
	Angle         int
	PeriodSeconds int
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
	Level             *int           // a planet's or building's upgrade level, from 0; nil for other objects
	Construction      *Construction  // a building's work under way; nil for none
	Scanner           *Scanner       // for a building that scans sectors; nil for other objects
	Moon              *Moon          // for a moon; nil for other objects
	HydrogenLeft      *int           // for an asteroid field: the whole hydrogen left in it for the viewing player
	HydrogenLeftFP3   *int           // the same in thousandths
	MakesShipments    bool           // it makes shipments
	MaxShipments      int            // the most shipments it offers at once
	HoldsShipments    bool           // ships can leave shipments here
	FreeRoom          int            // for one that holds shipments: the shipment slots free, overload allowed
	Dock              Point          // where a ship docks at it
	ShipmentTimer     *ShipmentTimer // for one that makes shipments: its timer; nil for others
	CanMakeShipments  bool           // it could make shipments now
	StorageMax        int            // for a building that stores artifacts: the most it holds
	Transfer          *Transfer      // for a building that transfers artifacts
	ArtifactBoost     *ArtifactBoost // for a planet that boosts artifacts
	CerberusBase      *CerberusBase  // for a Cerberus base
	Upgrading         bool           // a planet being colonised or upgraded
}

// Lane is a warp lane hub's lane.
type Lane struct {
	LinkedTo     ObjectID // the hub it is linked to, or None
	LastLinkedTo ObjectID // the hub it was last linked to, or None
	// ActivationTicksLeft is, while its link is active, the ticks it stays so; negative once it has lapsed or before
	// it was ever active.
	ActivationTicksLeft int
	ActivationSeconds   int // how long a link stays active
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
	Name        string
	Level       int // from 0 (the HUD shows one more)
	XP          int // experience now
	LevelXP     int // the experience the level starts at
	NextLevelXP int // the experience the next level starts at
	CreditCap   int
	Hydrogen    int // whole hydrogen now
	HydrogenCap int // the whole hydrogen storage holds
	// The hourly incomes, the corporation's bonus included, and the seconds to the next payment.
	CreditsPerHour, HydrogenPerHour, NextIncomeSeconds int
	Crystals                                           int
	Ships, ShipSlots                                   int   // the fleet slots in use and the slots the player has
	Corporation                                        int64 // the player's corporation; 0 for none
}

func shipmentOf(s *C.hslabs_shipment) Shipment {
	return Shipment{
		ID: ShipmentID(s.id), Destination: ObjectID(s.destination), Reward: int(s.reward),
		Slots: int(s.slots), Relic: s.relic != 0, ArtifactLevel: int(s.artifact_level),
		PickupRestrictedTo: PlayerID(s.pickup_restricted_to), ResourceType: int(s.resource_type),
		PaidCrystal: s.paid_crystal != 0, EverBoosted: s.ever_boosted != 0,
		ArtifactSlotType: int(s.artifact_slot_type), ArtifactSlotTypeName: C.GoString(&s.artifact_slot_type_name[0]),
		ArtifactCreditReward: int(s.artifact_credit_reward), ArtifactResearchSeconds: int(s.artifact_research_seconds),
		ArtifactYield: int(s.artifact_yield), QuantumArtifact: s.quantum_artifact != 0,
		QuantumBoosted: s.quantum_boosted != 0, QuantumCredits: int(s.quantum_credits), Origin: PlayerID(s.origin),
	}
}

// Counter reads the star's generation counter now, alone: what a scan reveals its sector from, as Star.Counter gives
// it. It is cheaper than ReadStar for a loop that follows each roll, such as a forecast's step. It returns ErrNoStar
// when the client is in no star.
func (c *Client) Counter() (int, error) {
	if c.c == nil {
		return 0, ErrClosed
	}
	var counter C.int
	var r C.hslabs_result
	run(func() { r = C.hslabs_read_counter(c.c, &counter) })
	if err := errorOf(result(r), "", ""); err != nil {
		return 0, err
	}
	return int(counter), nil
}

// ShipmentTimer is the timer that makes an object's shipments.
type ShipmentTimer struct {
	TicksToNext   int  // the ticks until it next fires
	PeriodSeconds int  // the time between firings at the object's level
	Generating    bool // it makes shipments now: on, and no artifact here
}

// Leg is a leg between two objects as the game's client flies it: through the warp lanes its search takes, else
// straight, a straight leg crossing a sector no one has explored being no leg the client sends.
type Leg struct {
	Hubs              []ObjectID // the hubs flown through, in order; empty for a straight leg
	Distance          int64      // the distance flown: through the hubs, their linked jumps free, or straight
	Straight          int        // the straight distance between the docks
	CrossesUnexplored bool       // the straight line crosses a sector no one has explored
}

// Leg reads the leg from one object's dock to another's. It returns ErrNotFound for no such object and ErrNoStar
// when the client is in no star.
func (c *Client) Leg(from, to ObjectID) (*Leg, error) {
	if c.c == nil {
		return nil, ErrClosed
	}
	var r C.hslabs_result
	var leg C.hslabs_leg
	var hubs []C.int
	run(func() {
		r = C.hslabs_read_leg(c.c, C.int(from), C.int(to), &leg, nil, 0)
		if r != C.HSLABS_OK || leg.hubs == 0 {
			return
		}
		hubs = make([]C.int, int(leg.hubs))
		r = C.hslabs_read_leg(c.c, C.int(from), C.int(to), &leg, &hubs[0], C.int(len(hubs)))
		hubs = hubs[:min(int(leg.hubs), len(hubs))]
	})
	if err := errorOf(result(r), "", ""); err != nil {
		return nil, err
	}
	out := &Leg{
		Hubs: make([]ObjectID, 0, len(hubs)), Distance: int64(leg.distance), Straight: int(leg.straight),
		CrossesUnexplored: leg.crosses_unexplored != 0,
	}
	for _, hub := range hubs {
		out.Hubs = append(out.Hubs, ObjectID(hub))
	}
	return out, nil
}

// TablesChecksum reads the data tables' checksum the client sends the server when it connects, as 32 lowercase
// hexadecimal digits: it names the set of tables the client runs. It returns ErrNotFound for a client that holds no
// tables, such as a forecast.
func (c *Client) TablesChecksum() (string, error) {
	if c.c == nil {
		return "", ErrClosed
	}
	var checksum [33]C.char
	var r C.hslabs_result
	run(func() { r = C.hslabs_read_tables_checksum(c.c, &checksum[0]) })
	if err := errorOf(result(r), "", ""); err != nil {
		return "", err
	}
	return C.GoString(&checksum[0]), nil
}

// CrystalsForSeconds reads what speeding up that many seconds costs in crystals, as the speed-up buttons price it. It
// returns ErrNoStar when the client is in no star.
func (c *Client) CrystalsForSeconds(seconds int) (int, error) {
	if c.c == nil {
		return 0, ErrClosed
	}
	var crystals C.int
	var r C.hslabs_result
	run(func() { r = C.hslabs_crystals_for_seconds(c.c, C.int(seconds), &crystals) })
	if err := errorOf(result(r), "", ""); err != nil {
		return 0, err
	}
	return int(crystals), nil
}

// CrystalsForSeconds reads what speeding up that many seconds costs in crystals from the game's tables, which stay
// loaded in the process once a client has loaded them, with no client open: for a program that prices between
// logins. It returns ErrNotFound before any client has loaded them.
func CrystalsForSeconds(seconds int) (int, error) {
	var crystals C.int
	var r C.hslabs_result
	run(func() { r = C.hslabs_crystals_for_seconds_in_tables(C.int(seconds), &crystals) })
	if err := errorOf(result(r), "", ""); err != nil {
		return 0, err
	}
	return int(crystals), nil
}

// SectorAt reads the sector at a point as the star's hex grid places it. It returns ErrNotFound outside the grid and
// ErrNoStar when the client is in no star.
func (c *Client) SectorAt(p Point) (Hex, error) {
	if c.c == nil {
		return Hex{}, ErrClosed
	}
	var q, r C.int
	var res C.hslabs_result
	run(func() { res = C.hslabs_read_sector_at(c.c, C.int(p.X), C.int(p.Y), &q, &r) })
	if res == C.HSLABS_REFUSED {
		return Hex{}, ErrNotFound
	}
	if err := errorOf(result(res), "", ""); err != nil {
		return Hex{}, err
	}
	return Hex{int(q), int(r)}, nil
}

// DroneSectors reads the sectors a Shipment Drone launched in a sector can reach: the sector itself and each the
// game's lane search finds accessible from it by a direct warp lane path that Cerberus does not hold, in the search's
// order. It returns ErrNotFound for no such sector and ErrNoStar when the client is in no star.
func (c *Client) DroneSectors(from Hex) ([]Hex, error) {
	if c.c == nil {
		return nil, ErrClosed
	}
	var r C.hslabs_result
	var qs, rs []C.int
	run(func() {
		var count C.int
		r = C.hslabs_read_drone_sectors(c.c, C.int(from.Q), C.int(from.R), nil, nil, 0, &count)
		if r != C.HSLABS_OK || count == 0 {
			return
		}
		qs, rs = make([]C.int, int(count)), make([]C.int, int(count))
		r = C.hslabs_read_drone_sectors(c.c, C.int(from.Q), C.int(from.R), &qs[0], &rs[0], count, &count)
		qs, rs = qs[:min(int(count), len(qs))], rs[:min(int(count), len(rs))]
	})
	if err := errorOf(result(r), "", ""); err != nil {
		return nil, err
	}
	sectors := make([]Hex, 0, len(qs))
	for i := range qs {
		sectors = append(sectors, Hex{int(qs[i]), int(rs[i])})
	}
	return sectors, nil
}

// DesignHold reads the shipment slots a ship would have in one of the player's saved designs (an index as Designs
// gives it): the ship's job capacity at its level and each module's extra trade slots at the player's level of it.
// It returns ErrNotFound for no such ship or design and ErrNoStar when the client is in no star.
func (c *Client) DesignHold(ship ObjectID, design int) (int, error) {
	if c.c == nil {
		return 0, ErrClosed
	}
	var hold C.int
	var r C.hslabs_result
	run(func() { r = C.hslabs_read_design_hold(c.c, C.int(ship), C.int(design), &hold) })
	if err := errorOf(result(r), "", ""); err != nil {
		return 0, err
	}
	return int(hold), nil
}

// MovePath reads the warp lane hubs a move of ship to destination would fly through, in order, as the client's own
// lane search gives them to the move MoveShip makes: empty for a straight flight. It returns a *RefusedError when there
// is no such move (no such ship or object, or the game has none there), and ErrNoStar when the client is in no star.
func (c *Client) MovePath(ship, destination ObjectID) ([]ObjectID, error) {
	if c.c == nil {
		return nil, ErrClosed
	}
	var r C.hslabs_result
	var hubs []C.int
	run(func() {
		var count C.int
		r = C.hslabs_read_move_path(c.c, C.int(ship), C.int(destination), nil, 0, &count)
		if r != C.HSLABS_OK || count == 0 {
			return
		}
		hubs = make([]C.int, int(count))
		r = C.hslabs_read_move_path(c.c, C.int(ship), C.int(destination), &hubs[0], count, &count)
		hubs = hubs[:min(int(count), len(hubs))]
	})
	if r == C.HSLABS_REFUSED {
		return nil, &RefusedError{Reason: "the game has no such move"}
	}
	if err := errorOf(result(r), "", ""); err != nil {
		return nil, err
	}
	path := make([]ObjectID, 0, len(hubs))
	for _, hub := range hubs {
		path = append(path, ObjectID(hub))
	}
	return path, nil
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
	for i := C.int(0); i < info.access_count; i++ {
		var player C.int64_t
		if C.hslabs_star_player_with_access(view, i, &player) == 0 {
			star.PlayersWithAccess = append(star.PlayersWithAccess, PlayerID(player))
		}
	}
	for i := C.int(0); i < info.player_count; i++ {
		var p C.hslabs_player_info
		if C.hslabs_star_player(view, i, &p) == 0 {
			star.Players = append(star.Players, playerInfoOf(&p))
		}
	}
	if info.quantum != 0 {
		star.Quantum = quantumOf(view, &info)
	}
	star.RedStarScannerLevel = int(info.red_star_scanner_level)
	star.Name = C.GoString(&info.name[0])
	for i := C.int(0); i < info.log_count; i++ {
		var e C.hslabs_log_entry
		if C.hslabs_star_log_entry(view, i, &e) != 0 {
			continue
		}
		entry := LogEntry{
			Type: C.GoString(&e._type[0]), Time: int(e.time), PlayerID: PlayerID(e.player_id), Object: ObjectID(e.object),
			Data: int(e.data), Position: Point{int(e.x), int(e.y)}, Channel: int(e.channel),
		}
		if e.has_player != 0 {
			player := playerInfoOf(&e.player)
			entry.Player = &player
		}
		if e.has_player2 != 0 {
			player := playerInfoOf(&e.player2)
			entry.Player2 = &player
		}
		star.Log = append(star.Log, entry)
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
				ActivationTicksLeft: int(o.lane_activation_ticks), ActivationSeconds: int(o.lane_activation_seconds),
			}
		}
		readObjectDetails(&o, &object)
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

func playerInfoOf(p *C.hslabs_player_info) PlayerInfo {
	return PlayerInfo{ID: PlayerID(p.id), Name: C.GoString(&p.name[0]), RedStarLevel: int(p.red_star_level)}
}

// quantumOf reads a Quantum Star's own data and its gates.
func quantumOf(view *C.hslabs_star_view, info *C.hslabs_star) *QuantumStarData {
	q := &QuantumStarData{
		Level: int(info.quantum_level), Alliance: int64(info.quantum_alliance),
		TicksToReveal: int(info.quantum_ticks_to_reveal), TicksToConceal: int(info.quantum_ticks_to_conceal),
		DaysPerReveal: int(info.quantum_days_per_reveal), HoursRushed: int(info.quantum_hours_rushed),
		Supernova:             int(info.quantum_supernova),
		LastTotalHydrogen:     int64(info.quantum_last_total_hydrogen),
		LastCollectedHydrogen: int64(info.quantum_last_collected_hydrogen),
		ShipmentMultiplierFP:  int(info.quantum_shipment_multiplier_fp),
		ShipmentsCollected:    int(info.quantum_shipments_collected),
		BasesDestroyed:        int(info.quantum_bases_destroyed), ShowIcePlanet: info.quantum_show_ice_planet != 0,
	}
	for i := C.int(0); i < info.gate_count; i++ {
		var g C.hslabs_quantum_gate
		if C.hslabs_star_quantum_gate(view, i, &g) != 0 {
			continue
		}
		gate := QuantumGate{Object: ObjectID(g.object), Boosts: g.boosts != 0}
		if g.has_member != 0 {
			member := playerInfoOf(&g.member)
			gate.Member = &member
		}
		q.Gates = append(q.Gates, gate)
	}
	return q
}

// readObjectDetails reads what an object is beyond its identity: its level, work, scanner, orbit, hydrogen and
// shipments.
func readObjectDetails(o *C.hslabs_object, object *Object) {
	if o.has_level != 0 {
		level := int(o.level)
		object.Level = &level
	}
	if o.under_construction != 0 {
		object.Construction = &Construction{
			SecondsLeft: int(o.construction_seconds_left), SecondsInAll: int(o.construction_seconds_in_all),
		}
	}
	if o.scanner != 0 {
		object.Scanner = &Scanner{
			TicksLeft: int(o.scan_ticks_left), SecondsLeft: int(o.scan_seconds_left), ScanSeconds: int(o.scan_seconds),
		}
		if o.scanning != 0 {
			object.Scanner.Target = &Hex{int(o.scan_q), int(o.scan_r)}
		}
	}
	if o.moon != 0 {
		object.Moon = &Moon{
			Size: int(o.moon_size), Planet: ObjectID(o.moon_planet), Center: Point{int(o.orbit_x), int(o.orbit_y)},
			Radius: int(o.orbit_radius), Angle: int(o.orbit_angle), PeriodSeconds: int(o.orbit_period_seconds),
		}
	}
	if o.has_hydrogen_left != 0 {
		left, fp3 := int(o.hydrogen_left), int(o.hydrogen_left_fp3)
		object.HydrogenLeft, object.HydrogenLeftFP3 = &left, &fp3
	}
	object.StorageMax = int(o.storage_max)
	if o.transfer != 0 {
		object.Transfer = &Transfer{HydrogenDeposit: int(o.transfer_hydrogen_deposit), Auto: o.transfer_auto != 0}
	}
	if o.artifact_boost != 0 {
		object.ArtifactBoost = &ArtifactBoost{Max: int(o.boost_max), Boosted: int(o.boost_count)}
	}
	if o.cerberus_base != 0 {
		object.CerberusBase = &CerberusBase{HP: int(o.base_hp), Shield: int(o.base_shield)}
		if o.base_vulnerable != 0 {
			player := playerInfoOf(&o.base_vulnerable_to)
			object.CerberusBase.VulnerableTo = &player
		}
	}
	object.Upgrading = o.upgrading != 0
	object.MakesShipments = o.makes_shipments != 0
	object.MaxShipments = int(o.max_shipments)
	object.HoldsShipments = o.holds_shipments != 0
	object.FreeRoom = int(o.free_room)
	object.Dock = Point{X: int(o.dock_x), Y: int(o.dock_y)}
	if o.has_shipment_timer != 0 {
		object.ShipmentTimer = &ShipmentTimer{
			TicksToNext: int(o.shipment_ticks_to_next), PeriodSeconds: int(o.shipment_period_seconds),
			Generating: o.shipment_generating != 0,
		}
	}
	object.CanMakeShipments = o.can_make_shipments_now != 0
}

func readSector(view *C.hslabs_star_view, i C.int, s *C.hslabs_sector) Sector {
	sector := Sector{
		Hex: Hex{int(s.q), int(s.r)}, Center: Point{int(s.x), int(s.y)},
		Explored: s.explored != 0, Cerberus: s.cerberus != 0, ScannedBy: ObjectID(s.scanned_by),
		ScanSecondsLeft: int(s.scan_seconds_left), Scannable: s.scannable != 0, NextFieldTicks: int(s.next_field_ticks),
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
		Drone: s.drone != 0, WhiteStarOnly: s.white_star_only != 0, Position: Point{int(s.x), int(s.y)}, HP: int(s.hp), MaxHP: int(s.max_hp),
		DockedAt: ObjectID(s.docked_at), Travelling: s.travelling != 0, PreparingToDepart: s.preparing_to_depart != 0,
		HoldUsed: int(s.hold_used), HoldSize: int(s.hold_size), Refittable: s.refittable != 0,
		HydrogenPer5000: int(s.hydrogen_per_5000), RushDiscount: int(s.rush_discount),
	}
	if s.shipment_drone != 0 {
		ship.ShipmentDrone = &ShipmentDrone{Hydrogen: int(s.drone_hydrogen), SecondsLeft: int(s.drone_seconds_left)}
	}
	if s.has_drone_bay != 0 {
		ship.DroneBay = &DroneBay{
			Slot: int(s.drone_bay_slot), Hold: int(s.drone_bay_hold), LaunchHydrogen: int(s.drone_bay_launch_hydrogen),
		}
		if s.has_drone_payout != 0 {
			percent := int(s.drone_payout_percent)
			ship.DroneBay.PayoutPercent = &percent
		}
	}
	if s.has_drone_root != 0 {
		ship.DroneRoot = &Point{int(s.drone_root_x), int(s.drone_root_y)}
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
				SpeedsMining: m.speeds_mining != 0, Unlocked: m.unlocked != 0, LaunchesDrone: m.launches_drone != 0,
				NeedsTarget: m.needs_target != 0,
			})
		}
	}
	for j := C.int(0); j < s.wears_count; j++ {
		var design C.int
		if C.hslabs_star_ship_wears(view, i, j, &design) == 0 {
			ship.Wears = append(ship.Wears, int(design))
		}
	}
	for j := C.int(0); j < s.slot_count; j++ {
		var slotType C.int
		if C.hslabs_star_ship_slot(view, i, j, &slotType) == 0 {
			ship.SlotTypes = append(ship.SlotTypes, int(slotType))
		}
	}
	var mi C.hslabs_miner
	if s.miner != 0 && C.hslabs_star_ship_miner(view, i, &mi) == 0 {
		miner := &Miner{
			Mining: mi.mining != 0, TargetField: ObjectID(mi.target_field),
			HydrogenFP3: int(mi.hydrogen_fp3), CapacityFP3: int(mi.capacity_fp3), ProgramLength: int(mi.program_length),
			WaitingForStorage: mi.waiting_for_storage != 0,
		}
		if mi.has_mining_sector != 0 {
			miner.MiningSector = &Hex{int(mi.mining_q), int(mi.mining_r)}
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
		HydrogenFP3: int(p.hydrogen_fp3), Name: C.GoString(&p.name[0]), Level: int(p.level), XP: int(p.xp),
		LevelXP: int(p.level_xp), NextLevelXP: int(p.next_level_xp), CreditCap: int(p.credit_cap),
		Hydrogen: int(p.hydrogen), HydrogenCap: int(p.hydrogen_cap), CreditsPerHour: int(p.credits_per_hour),
		HydrogenPerHour: int(p.hydrogen_per_hour), NextIncomeSeconds: int(p.next_income_seconds),
		Crystals: int(p.crystals), Ships: int(p.ships), ShipSlots: int(p.ship_slots), Corporation: int64(p.corporation),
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

// InfoRow is a row of an object's info screen, as the client's info dialog lists it: the game's text ids for its
// label, the hint its info button gives and the unit its value is wrapped in, and its value now and at the next level,
// for the upgrade screen to show the change.
type InfoRow struct {
	Label       string   // its label's text id
	Description string   // the text id of its hint; empty for none
	Unit        string   // the text id its value is wrapped in, such as TID_INFO_VALUE_PER_DAY; empty for none
	Kind        InfoKind // how its value shows
	Now         int64    // its value now
	Next        *int64   // its value at the next level; nil for a row with none
	Of          int      // the most a level row's value goes to ("3 / 12"); 0 for none
	Resource    int      // the icon beside its value: InfoCredits, InfoHydrogen or InfoNoIcon
	Boosted     bool     // raised by a starter pack's shipment boost
	UpgradeOnly bool     // shown on the upgrade screen only, for what comes at the next level alone
}

// InfoKind is how an info row's value shows.
type InfoKind int

// The kinds of info row values.
const (
	InfoCount     InfoKind = iota // a number
	InfoSeconds                   // seconds, shown as a time
	InfoPercent                   // a percentage
	InfoCountdown                 // seconds to a reward, shown once due as available now (TID_INFO_REWARD_AVAILABLE_NOW)
)

// The icons an info row shows beside its value.
const (
	InfoNoIcon   = -1
	InfoCredits  = 0
	InfoHydrogen = 1
)

// ReadInfo gives the rows of an object's info screen, as the client's info dialog lists them for the player: so far a
// planet's and a building's, and none for an object whose rows the SDK does not give yet. ErrNotFound for no such
// object, ErrNoStar when the client is in no star.
func (c *Client) ReadInfo(object ObjectID) ([]InfoRow, error) {
	if c.c == nil {
		return nil, ErrClosed
	}
	var rows []InfoRow
	var r C.hslabs_result
	run(func() {
		var view *C.hslabs_info_view
		r = C.hslabs_read_info(c.c, C.int(object), &view)
		if r != C.HSLABS_OK {
			return
		}
		defer C.hslabs_free_info(view)
		n := C.hslabs_info_count(view)
		rows = make([]InfoRow, 0, int(n))
		for i := C.int(0); i < n; i++ {
			var row C.hslabs_info_row
			if C.hslabs_info_row_at(view, i, &row) != 0 {
				continue
			}
			read := InfoRow{
				Label: C.GoString(&row.label[0]), Description: C.GoString(&row.description[0]),
				Unit: C.GoString(&row.unit[0]), Kind: InfoKind(row.kind), Now: int64(row.now), Of: int(row.of),
				Resource: int(row.resource), Boosted: row.boosted != 0, UpgradeOnly: row.upgrade_only != 0,
			}
			if row.has_next != 0 {
				next := int64(row.next)
				read.Next = &next
			}
			rows = append(rows, read)
		}
	})
	if err := errorOf(result(r), "", ""); err != nil {
		return nil, err
	}
	return rows, nil
}

// ChatLine is a line of a chat page: a player's chat line, or a notice the page shows among them, such as a shared
// star view or a corporation member joining.
type ChatLine struct {
	ID          int64       // the server's id of the line
	Type        string      // its type, by the game's name, such as "ChatLine" or "AllianceJoin"
	Sender      *PlayerInfo // who sent it; nil for none
	Sent        time.Time   // when it was sent
	Text        string      // its text
	Channel     int         // its channel
	IntParam    int         // what a notice is about, by its type; -1 for none
	LongParam   int64       // a shared view's star, for one; -1 for none
	StringParam string      // a notice's text parameter
}

// ReadChat gives a chat page's lines, oldest first, as the chat window keeps them from what the server sends: the star
// system page's for the star the client is in, else none. It needs no step.
func (c *Client) ReadChat(page ChatPage) ([]ChatLine, error) {
	if c.c == nil {
		return nil, ErrClosed
	}
	var lines []ChatLine
	var r C.hslabs_result
	run(func() {
		var view *C.hslabs_chat_view
		r = C.hslabs_read_chat(c.c, C.hslabs_chat_page(page), &view)
		if r != C.HSLABS_OK {
			return
		}
		defer C.hslabs_free_chat(view)
		n := C.hslabs_chat_count(view)
		lines = make([]ChatLine, 0, int(n))
		for i := C.int(0); i < n; i++ {
			var line C.hslabs_chat_line
			if C.hslabs_chat_line_at(view, i, &line) != 0 {
				continue
			}
			read := ChatLine{
				ID: int64(line.id), Type: C.GoString(&line._type[0]), Sent: time.UnixMilli(int64(line.sent_milliseconds)).UTC(),
				Text: C.GoString(&line.text[0]), Channel: int(line.channel), IntParam: int(line.int_param),
				LongParam: int64(line.long_param), StringParam: C.GoString(&line.string_param[0]),
			}
			if line.has_sender != 0 {
				sender := playerInfoOf(&line.sender)
				read.Sender = &sender
			}
			lines = append(lines, read)
		}
	})
	if err := errorOf(result(r), "", ""); err != nil {
		return nil, err
	}
	return lines, nil
}
