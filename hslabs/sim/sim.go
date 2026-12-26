// Package sim is the SDK's local simulation: forecasts, copies of the star a client is in and of its player, that the
// library plays on and changes on this machine alone.
//
// Nothing here talks to the game's server, and nothing here touches the client a forecast was made from: a forecast
// has its own star and its own player, and every function but Forecast and IsForecast returns a *hslabs.RefusedError
// for a client that is not one. Use it to see what orders would do before giving them, to plan from a counter or a
// finish, and to set up the state a test needs. The changes (credits, hydrogen, shipments, artifacts, designs,
// buildings, time away) are ones only the server makes of a real star; on a forecast they stand in for it.
//
// A holder is a planet or station (its shipments waiting) or a ship (its cargo), by object id; a shipment is named by
// its id, as hslabs.Shipment's ID gives it. hslabs.ErrNotFound is returned for no such holder or shipment.
package sim

/*
#cgo CFLAGS: -I${SRCDIR}/../../include
#cgo LDFLAGS: -lhslabs
#include <hslabs_sim.h>
#include <stdlib.h>
extern int hslabsSimStep(void *context, int ticks);
*/
import "C"

import (
	"runtime/cgo"
	"time"
	"unsafe"

	"github.com/hades-star-labs/sdk-go/hslabs"
	"github.com/hades-star-labs/sdk-go/hslabs/internal/simlink"
)

// Forecast opens a forecast: a client on copies of the star c is in now and of its player, played on by the star's
// own logic. Its orders and views work on the copies: Send schedules an order into the copy as the server would take
// it (the client's checks, the server's preparation, then the copy's next tick) and never sends it to the server, and
// returns a *hslabs.RefusedError with the game's reason when the server would refuse it. The client's records of
// orders in flight are of the client's star and play no part. A forecast does not connect or visit. Its player stays
// as it was made unless changed here: what the server adds as the star plays on (credits for deliveries, hydrogen
// from mining) does not reach it. Close it before c. It returns hslabs.ErrNoStar when c is in no star.
func Forecast(c *hslabs.Client) (*hslabs.Client, error) {
	made, err := simlink.Open(c, func(client unsafe.Pointer, forecast *unsafe.Pointer) int32 {
		var f *C.hslabs_client
		r := C.hslabs_sim_open_forecast((*C.hslabs_client)(client), &f)
		*forecast = unsafe.Pointer(f)
		return int32(r)
	})
	if err != nil {
		return nil, err
	}
	return made.(*hslabs.Client), nil
}

// IsForecast reports whether c is a forecast.
func IsForecast(c *hslabs.Client) bool { return simlink.IsForecast(c) }

// call runs one of the C API's sim functions on f's C client.
func call(f *hslabs.Client, do func(client *C.hslabs_client, outcome *C.hslabs_outcome) C.hslabs_result) error {
	return simlink.Call(f, func(client, outcome unsafe.Pointer) int32 {
		return int32(do((*C.hslabs_client)(client), (*C.hslabs_outcome)(outcome)))
	})
}

// Tick plays a forecast's star on by ticks of its own logic, the orders scheduled for them run. step, when not nil, is
// called on the game thread after each tick with the ticks played so far, and stops there by returning false; it may
// read the forecast and send it orders.
func Tick(f *hslabs.Client, ticks int, step func(played int) bool) error {
	if step == nil {
		return call(f, func(c *C.hslabs_client, o *C.hslabs_outcome) C.hslabs_result {
			return C.hslabs_sim_tick(c, C.int(ticks), nil, nil, o)
		})
	}
	h := cgo.NewHandle(step)
	defer h.Delete()
	return call(f, func(c *C.hslabs_client, o *C.hslabs_outcome) C.hslabs_result {
		return C.hslabs_sim_tick(c, C.int(ticks), (*[0]byte)(C.hslabsSimStep), unsafe.Pointer(&h), o)
	})
}

//export hslabsSimStep
func hslabsSimStep(context unsafe.Pointer, ticks C.int) C.int {
	step, ok := (*cgo.Handle)(context).Value().(func(int) bool)
	if ok && step(int(ticks)) {
		return 1
	}
	return 0
}

// PlayTimeAway plays a forecast's star on through away, in whole seconds, as the game catches a star up when the
// player logs in (LogicSolarSystem.FastForwardSystem): what runs out while away (scans, research, travel) finishes,
// and the counter rolls as it would have.
func PlayTimeAway(f *hslabs.Client, away time.Duration) error {
	return call(f, func(c *C.hslabs_client, o *C.hslabs_outcome) C.hslabs_result {
		return C.hslabs_sim_play_time_away(c, C.int(away/time.Second), o)
	})
}

// RollCounter rolls a forecast's counter n times now, as the star rolls it: what is revealed or generated next is
// drawn from its value then.
func RollCounter(f *hslabs.Client, n int) error {
	return call(f, func(c *C.hslabs_client, o *C.hslabs_outcome) C.hslabs_result {
		return C.hslabs_sim_roll_counter(c, C.int(n), o)
	})
}

// RevealSector finishes now, on a forecast's star, the scan of sector (q, r) by the player's building scanner, as its
// count running out does: the sector is revealed from the counter's value now. It returns hslabs.ErrNotFound for no
// building that scans sectors.
func RevealSector(f *hslabs.Client, scanner hslabs.ObjectID, q, r int) error {
	return call(f, func(c *C.hslabs_client, o *C.hslabs_outcome) C.hslabs_result {
		return C.hslabs_sim_reveal_sector(c, C.int(scanner), C.int(q), C.int(r), o)
	})
}

// SetCredits gives a forecast's player credits stored, past its storage if more.
func SetCredits(f *hslabs.Client, credits int) error {
	return call(f, func(c *C.hslabs_client, o *C.hslabs_outcome) C.hslabs_result {
		return C.hslabs_sim_set_credits(c, C.int(credits), o)
	})
}

// AddCredits adds credits to a forecast's player as income is, up to its storage: for what the server pays, such as
// collected research.
func AddCredits(f *hslabs.Client, credits int) error {
	return call(f, func(c *C.hslabs_client, o *C.hslabs_outcome) C.hslabs_result {
		return C.hslabs_sim_add_credits(c, C.int(credits), o)
	})
}

// PlaceBuilding puts a new building of a type (as the building tables name it, such as "WarpLaneHub") in a forecast,
// its player's, at a place, finished: as a purchase makes it, built at once, with none of the purchase's checks or
// costs. It gives the building's object id; hslabs.ErrNotFound for no such type.
func PlaceBuilding(f *hslabs.Client, typ string, at hslabs.Point) (hslabs.ObjectID, error) {
	name := C.CString(typ)
	defer C.free(unsafe.Pointer(name))
	var building C.int
	err := call(f, func(c *C.hslabs_client, o *C.hslabs_outcome) C.hslabs_result {
		return C.hslabs_sim_place_building(c, name, C.int(at.X), C.int(at.Y), &building, o)
	})
	if err != nil {
		return hslabs.None, err
	}
	return hslabs.ObjectID(building), nil
}

// SetHydrogen gives a forecast's player hydrogen stored.
func SetHydrogen(f *hslabs.Client, hydrogen int) error {
	return call(f, func(c *C.hslabs_client, o *C.hslabs_outcome) C.hslabs_result {
		return C.hslabs_sim_set_hydrogen(c, C.int(hydrogen), o)
	})
}

// RemoveDesign deletes a forecast's player's saved design at an index (as hslabs.Design's Index gives it), as the
// server deletes it when the design library's delete asks: the designs after it move up one. hslabs.ErrNotFound for no
// design there.
func RemoveDesign(f *hslabs.Client, design int) error {
	return call(f, func(c *C.hslabs_client, o *C.hslabs_outcome) C.hslabs_result {
		return C.hslabs_sim_remove_design(c, C.int(design), o)
	})
}

// NewShipment is a shipment for AddShipment.
type NewShipment struct {
	ID          hslabs.ShipmentID // not one the star uses already
	Destination hslabs.ObjectID   // the object it is bound for
	Reward      int               // credits on delivery
}

// AddShipment puts a new shipment at the end of holder's shipments. It returns a *hslabs.RefusedError for an id the
// holder holds already.
func AddShipment(f *hslabs.Client, holder hslabs.ObjectID, s NewShipment) error {
	return call(f, func(c *C.hslabs_client, o *C.hslabs_outcome) C.hslabs_result {
		return C.hslabs_sim_add_shipment(c, C.int(holder), C.int(s.ID), C.int(s.Destination), C.int(s.Reward), o)
	})
}

// RemoveShipment takes shipment out of holder's shipments.
func RemoveShipment(f *hslabs.Client, holder hslabs.ObjectID, shipment hslabs.ShipmentID) error {
	return call(f, func(c *C.hslabs_client, o *C.hslabs_outcome) C.hslabs_result {
		return C.hslabs_sim_remove_shipment(c, C.int(holder), C.int(shipment), o)
	})
}

// MoveShipment moves shipment from from's shipments to the end of to's, as it is.
func MoveShipment(f *hslabs.Client, from, to hslabs.ObjectID, shipment hslabs.ShipmentID) error {
	return call(f, func(c *C.hslabs_client, o *C.hslabs_outcome) C.hslabs_result {
		return C.hslabs_sim_move_shipment(c, C.int(from), C.int(to), C.int(shipment), o)
	})
}

// SetShipmentAside takes a shipment out of a holder's shipments and keeps it, out of the forecast's star, until
// LandShipment puts it back: as another player's transport takes one away for a while. A *hslabs.RefusedError when the
// forecast keeps one with that id already.
func SetShipmentAside(f *hslabs.Client, holder hslabs.ObjectID, shipment hslabs.ShipmentID) error {
	return call(f, func(c *C.hslabs_client, o *C.hslabs_outcome) C.hslabs_result {
		return C.hslabs_sim_set_shipment_aside(c, C.int(holder), C.int(shipment), o)
	})
}

// LandShipment puts the shipment set aside with that id, as it was, at the end of a holder's shipments: as another
// player's transport drops one. hslabs.ErrNotFound for none set aside with that id; a *hslabs.RefusedError for an id
// the holder holds already.
func LandShipment(f *hslabs.Client, shipment hslabs.ShipmentID, holder hslabs.ObjectID) error {
	return call(f, func(c *C.hslabs_client, o *C.hslabs_outcome) C.hslabs_result {
		return C.hslabs_sim_land_shipment(c, C.int(shipment), C.int(holder), o)
	})
}

// SetShipmentDestination binds shipment in holder for destination.
func SetShipmentDestination(f *hslabs.Client, holder hslabs.ObjectID, shipment hslabs.ShipmentID,
	destination hslabs.ObjectID,
) error {
	return call(f, func(c *C.hslabs_client, o *C.hslabs_outcome) C.hslabs_result {
		return C.hslabs_sim_set_shipment_destination(c, C.int(holder), C.int(shipment), C.int(destination), o)
	})
}

// SetArtifact makes the artifact that shipment in holder carries of level (from 0; 0 is a strategic artifact's
// level) and taking slots of a hold. It returns a *hslabs.RefusedError for a shipment that carries no artifact.
func SetArtifact(f *hslabs.Client, holder hslabs.ObjectID, shipment hslabs.ShipmentID, level, slots int) error {
	return call(f, func(c *C.hslabs_client, o *C.hslabs_outcome) C.hslabs_result {
		return C.hslabs_sim_set_artifact(c, C.int(holder), C.int(shipment), C.int(level), C.int(slots), o)
	})
}

// RemoveWaitingArtifact takes the last artifact waiting at research station station, one not under research, out of
// its queue, which frees a place in it. It returns hslabs.ErrNotFound for no research station and a
// *hslabs.RefusedError when none waits.
func RemoveWaitingArtifact(f *hslabs.Client, station hslabs.ObjectID) error {
	return call(f, func(c *C.hslabs_client, o *C.hslabs_outcome) C.hslabs_result {
		return C.hslabs_sim_remove_waiting_artifact(c, C.int(station), o)
	})
}
