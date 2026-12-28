package hslabs

// #include <hslabs.h>
import "C"

// ObjectID is a ship's or other object's id in the star the client is in.
type ObjectID int

// None is no object: a waypoint in open space, a ship docked nowhere, a scanner scanning nothing.
const None ObjectID = -1

// StarID is a star's id.
type StarID int64

// PlayerID is a player's id; 0 is no player.
type PlayerID int64

// ShipmentID is a shipment's or artifact's id.
type ShipmentID int

// Point is a place in a star, in the game's units.
type Point struct{ X, Y int }

// Hex is a sector of a star's grid, by the game's axial coordinates.
type Hex struct{ Q, R int }

// ShipmentSort is how the trade dialog sorts the shipments offered; Load All and Load Similar follow its order.
type ShipmentSort int

// The trade dialog's sort orders.
const (
	SortDistanceAscending  ShipmentSort = C.HSLABS_SORT_DISTANCE_ASCENDING
	SortDistanceDescending ShipmentSort = C.HSLABS_SORT_DISTANCE_DESCENDING
	SortRewardAscending    ShipmentSort = C.HSLABS_SORT_REWARD_ASCENDING
	SortRewardDescending   ShipmentSort = C.HSLABS_SORT_REWARD_DESCENDING
)

// Order is an order the game's UI sends: one of the types in orders.go, given to Client.Plan or Client.Send.
type Order interface {
	call(c *C.hslabs_client, send C.int, o *C.hslabs_outcome) C.hslabs_result
}

// Outcome is what an order planned or sent costs, and what it leads to.
type Outcome struct {
	HydrogenFP3  int // in thousandths of hydrogen
	Credits      int
	Crystals     int
	Ships        int      // a jump: how many ships jump
	VisitsTarget bool     // a jump with Follow: the client then visits the star jumped to
	TargetStar   StarID   // a jump: the star it jumps to
	Seconds      int      // a scan, or a planet or building upgrade: how long it takes
	Scanner      ObjectID // a scan: the scanner
	Shipments    int      // a trade dialog order: the shipments it loads or unloads
	Command      string   // a planned or sent order: its command, as Message.Command names it
}

func outcomeOf(c *C.hslabs_outcome) Outcome {
	return Outcome{
		HydrogenFP3:  int(c.hydrogen_fp3),
		Credits:      int(c.credits),
		Crystals:     int(c.crystals),
		Ships:        int(c.ships),
		VisitsTarget: c.visits_target != 0,
		TargetStar:   StarID(c.target_star),
		Seconds:      int(c.seconds),
		Scanner:      ObjectID(c.scanner),
		Shipments:    int(c.shipments),
		Command:      C.GoString(&c.command[0]),
	}
}
