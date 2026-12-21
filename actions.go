package hslabs

/*
#include <hslabs.h>
#include <stdlib.h>
*/
import "C"

import "unsafe"

// The actions: one for each button of the game's UI that sends something. Each runs the game's own checks; with send
// false it only plans (Planned, or Refused with the game's reason), with send true it then sends the order as the UI
// would. docs/actions.md in the SDK lists the button each one matches.

// ShipmentSort is how the trade dialog sorts the shipments offered; Load All and Load Similar follow its order.
type ShipmentSort int

const (
	SortDistanceAscending  ShipmentSort = 0
	SortDistanceDescending ShipmentSort = 1
	SortRewardAscending    ShipmentSort = 2
	SortRewardDescending   ShipmentSort = 3
)

// MoveShip moves the ship to an object of the star; departLater: in a Red Star, the "depart later" answer.
func (c *Client) MoveShip(ship int, destination int, departLater bool, send bool) Outcome {
	return c.act(func(o *C.hslabs_outcome) C.hslabs_result {
		return C.hslabs_move_ship(c.c, C.int(ship), C.int(destination), cbool(departLater), cbool(send), o)
	})
}

// RemoveLastWaypoint removes the last waypoint of the ship's route.
func (c *Client) RemoveLastWaypoint(ship int, send bool) Outcome {
	return c.act(func(o *C.hslabs_outcome) C.hslabs_result {
		return C.hslabs_remove_last_waypoint(c.c, C.int(ship), cbool(send), o)
	})
}

// DepartNow departs the ship now.
func (c *Client) DepartNow(ship int, send bool) Outcome {
	return c.act(func(o *C.hslabs_outcome) C.hslabs_result {
		return C.hslabs_depart_now(c.c, C.int(ship), cbool(send), o)
	})
}

// CancelDeparture cancels the ship's departure.
func (c *Client) CancelDeparture(ship int, send bool) Outcome {
	return c.act(func(o *C.hslabs_outcome) C.hslabs_result {
		return C.hslabs_cancel_departure(c.c, C.int(ship), cbool(send), o)
	})
}

// ActivateModule activates the module in the ship's slot; target: the object or ship picked, or -1 for a module that takes none.
func (c *Client) ActivateModule(ship int, slot int, target int, send bool) Outcome {
	return c.act(func(o *C.hslabs_outcome) C.hslabs_result {
		return C.hslabs_activate_module(c.c, C.int(ship), C.int(slot), C.int(target), cbool(send), o)
	})
}

// Jump jumps the ship through the gate it is docked at; follow and all: the jump dialog's toggles.
func (c *Client) Jump(ship int, follow bool, all bool, send bool) Outcome {
	return c.act(func(o *C.hslabs_outcome) C.hslabs_result {
		return C.hslabs_jump(c.c, C.int(ship), cbool(follow), cbool(all), cbool(send), o)
	})
}

// ScanSector scans a Yellow Star's sector, by the game's hex coordinates, with the scanner the game finds beside it.
func (c *Client) ScanSector(q int, r int, send bool) Outcome {
	return c.act(func(o *C.hslabs_outcome) C.hslabs_result {
		return C.hslabs_scan_sector(c.c, C.int(q), C.int(r), cbool(send), o)
	})
}

// ScanSectorWith scans the sector with the given scanner.
func (c *Client) ScanSectorWith(scanner int, q int, r int, send bool) Outcome {
	return c.act(func(o *C.hslabs_outcome) C.hslabs_result {
		return C.hslabs_scan_sector_with(c.c, C.int(scanner), C.int(q), C.int(r), cbool(send), o)
	})
}

// FinishScanNow finishes the scanner's scan at once, for crystals.
func (c *Client) FinishScanNow(scanner int, send bool) Outcome {
	return c.act(func(o *C.hslabs_outcome) C.hslabs_result {
		return C.hslabs_finish_scan_now(c.c, C.int(scanner), cbool(send), o)
	})
}

// ClaimResearch collects what the research station has finished: every item when slot is -1, or the item in slot.
func (c *Client) ClaimResearch(station int, slot int, send bool) Outcome {
	return c.act(func(o *C.hslabs_outcome) C.hslabs_result {
		return C.hslabs_claim_research(c.c, C.int(station), C.int(slot), cbool(send), o)
	})
}

// LinkWarpLanes links the player's warp lane hub to another of the player's hubs.
func (c *Client) LinkWarpLanes(hub int, other int, send bool) Outcome {
	return c.act(func(o *C.hslabs_outcome) C.hslabs_result {
		return C.hslabs_link_warp_lanes(c.c, C.int(hub), C.int(other), cbool(send), o)
	})
}

// RefitFromDesign refits the ship from one of the designs DesignsForShip gives.
func (c *Client) RefitFromDesign(ship int, design int, send bool) Outcome {
	return c.act(func(o *C.hslabs_outcome) C.hslabs_result {
		return C.hslabs_refit_from_design(c.c, C.int(ship), C.int(design), cbool(send), o)
	})
}

// LinkWeapon links the weapon in the ship's slot (a Chain Ray) to the weapon of the ship target.
func (c *Client) LinkWeapon(ship int, slot int, target int, send bool) Outcome {
	return c.act(func(o *C.hslabs_outcome) C.hslabs_result {
		return C.hslabs_link_weapon(c.c, C.int(ship), C.int(slot), C.int(target), cbool(send), o)
	})
}

// UnlinkWeapon unlinks the weapon in the ship's slot from the ship it is linked to.
func (c *Client) UnlinkWeapon(ship int, slot int, send bool) Outcome {
	return c.act(func(o *C.hslabs_outcome) C.hslabs_result {
		return C.hslabs_unlink_weapon(c.c, C.int(ship), C.int(slot), cbool(send), o)
	})
}

// UnlinkWarpLane unlinks the player's warp lane hub from the hub it is linked to.
func (c *Client) UnlinkWarpLane(hub int, send bool) Outcome {
	return c.act(func(o *C.hslabs_outcome) C.hslabs_result {
		return C.hslabs_unlink_warp_lane(c.c, C.int(hub), cbool(send), o)
	})
}

// RelinkAllWarpLanes relinks every unlinked warp lane of the star's.
func (c *Client) RelinkAllWarpLanes(send bool) Outcome {
	return c.act(func(o *C.hslabs_outcome) C.hslabs_result { return C.hslabs_relink_all_warp_lanes(c.c, cbool(send), o) })
}

// UpgradeBuilding upgrades the player's building a level.
func (c *Client) UpgradeBuilding(building int, send bool) Outcome {
	return c.act(func(o *C.hslabs_outcome) C.hslabs_result {
		return C.hslabs_upgrade_building(c.c, C.int(building), cbool(send), o)
	})
}

// FinishConstructionNow finishes the construction or upgrade of the player's building at once, for crystals.
func (c *Client) FinishConstructionNow(building int, send bool) Outcome {
	return c.act(func(o *C.hslabs_outcome) C.hslabs_result {
		return C.hslabs_finish_construction_now(c.c, C.int(building), cbool(send), o)
	})
}

// CancelConstruction cancels the construction of the player's building; the game refunds part of its cost.
func (c *Client) CancelConstruction(building int, send bool) Outcome {
	return c.act(func(o *C.hslabs_outcome) C.hslabs_result {
		return C.hslabs_cancel_construction(c.c, C.int(building), cbool(send), o)
	})
}

// RepairShipNow repairs the player's ship at once, for crystals.
func (c *Client) RepairShipNow(ship int, send bool) Outcome {
	return c.act(func(o *C.hslabs_outcome) C.hslabs_result {
		return C.hslabs_repair_ship_now(c.c, C.int(ship), cbool(send), o)
	})
}

// FinishResearchNow finishes the research in slot at once, for crystals.
func (c *Client) FinishResearchNow(station int, slot int, send bool) Outcome {
	return c.act(func(o *C.hslabs_outcome) C.hslabs_result {
		return C.hslabs_finish_research_now(c.c, C.int(station), C.int(slot), cbool(send), o)
	})
}

// FinishAllResearchNow finishes every research at once and collects it all, for crystals.
func (c *Client) FinishAllResearchNow(station int, send bool) Outcome {
	return c.act(func(o *C.hslabs_outcome) C.hslabs_result {
		return C.hslabs_finish_all_research_now(c.c, C.int(station), cbool(send), o)
	})
}

// SalvageResearch salvages the artifact in slot for credits instead of researching it.
func (c *Client) SalvageResearch(station int, slot int, send bool) Outcome {
	return c.act(func(o *C.hslabs_outcome) C.hslabs_result {
		return C.hslabs_salvage_research(c.c, C.int(station), C.int(slot), cbool(send), o)
	})
}

// SalvageShipArtifacts salvages for credits every artifact aboard the ships docked at the research station.
func (c *Client) SalvageShipArtifacts(station int, send bool) Outcome {
	return c.act(func(o *C.hslabs_outcome) C.hslabs_result {
		return C.hslabs_salvage_ship_artifacts(c.c, C.int(station), cbool(send), o)
	})
}

// SwapResearch swaps the research items in slots a and b.
func (c *Client) SwapResearch(station int, a int, b int, send bool) Outcome {
	return c.act(func(o *C.hslabs_outcome) C.hslabs_result {
		return C.hslabs_swap_research(c.c, C.int(station), C.int(a), C.int(b), cbool(send), o)
	})
}

// LoadShipment loads a shipment offered where the transport is docked.
func (c *Client) LoadShipment(transport int, shipment int, send bool) Outcome {
	return c.act(func(o *C.hslabs_outcome) C.hslabs_result {
		return C.hslabs_load_shipment(c.c, C.int(transport), C.int(shipment), cbool(send), o)
	})
}

// UnloadShipment unloads a shipment the transport carries.
func (c *Client) UnloadShipment(transport int, shipment int, send bool) Outcome {
	return c.act(func(o *C.hslabs_outcome) C.hslabs_result {
		return C.hslabs_unload_shipment(c.c, C.int(transport), C.int(shipment), cbool(send), o)
	})
}

// LoadAllShipments is the trade dialog's Load All, in the dialog's sort order.
func (c *Client) LoadAllShipments(transport int, sort ShipmentSort, send bool) Outcome {
	return c.act(func(o *C.hslabs_outcome) C.hslabs_result {
		return C.hslabs_load_all_shipments(c.c, C.int(transport), C.hslabs_shipment_sort(sort), cbool(send), o)
	})
}

// LoadSimilarShipments is the trade dialog's Load Similar, in the dialog's sort order.
func (c *Client) LoadSimilarShipments(transport int, sort ShipmentSort, send bool) Outcome {
	return c.act(func(o *C.hslabs_outcome) C.hslabs_result {
		return C.hslabs_load_similar_shipments(c.c, C.int(transport), C.hslabs_shipment_sort(sort), cbool(send), o)
	})
}

// UnloadAllShipments is the trade dialog's Unload All.
func (c *Client) UnloadAllShipments(transport int, send bool) Outcome {
	return c.act(func(o *C.hslabs_outcome) C.hslabs_result {
		return C.hslabs_unload_all_shipments(c.c, C.int(transport), cbool(send), o)
	})
}

// LoadArtifact loads an artifact (its shipment id) stored at a Quantum Star gate or an Artifact Storage Station onto
// a transport docked there: transport's id, or negative for the first the dialog offers.
func (c *Client) LoadArtifact(storage int, artifact int, transport int, send bool) Outcome {
	return c.act(func(o *C.hslabs_outcome) C.hslabs_result {
		return C.hslabs_load_artifact(c.c, C.int(storage), C.int(artifact), C.int(transport), cbool(send), o)
	})
}

// UnloadArtifact unloads an artifact (its shipment id) from a docked transport into the storage; transport as for
// LoadArtifact.
func (c *Client) UnloadArtifact(storage int, artifact int, transport int, send bool) Outcome {
	return c.act(func(o *C.hslabs_outcome) C.hslabs_result {
		return C.hslabs_unload_artifact(c.c, C.int(storage), C.int(artifact), C.int(transport), cbool(send), o)
	})
}

// DepositTransferHydrogen deposits hydrogen at the player's own station for Quantum Transfer, the amount the dialog
// offers.
func (c *Client) DepositTransferHydrogen(station int, send bool) Outcome {
	return c.act(func(o *C.hslabs_outcome) C.hslabs_result {
		return C.hslabs_deposit_transfer_hydrogen(c.c, C.int(station), cbool(send), o)
	})
}

// SetQuantumTransfer turns Quantum Transfer on or off at the player's own station.
func (c *Client) SetQuantumTransfer(station int, enabled bool, send bool) Outcome {
	return c.act(func(o *C.hslabs_outcome) C.hslabs_result {
		return C.hslabs_set_quantum_transfer(c.c, C.int(station), cbool(enabled), cbool(send), o)
	})
}

// SwapStoredArtifacts swaps the places of two artifacts (their shipment ids) stored in the storage the player
// manages, as dragging one onto the other does.
func (c *Client) SwapStoredArtifacts(storage int, artifact int, other int, send bool) Outcome {
	return c.act(func(o *C.hslabs_outcome) C.hslabs_result {
		return C.hslabs_swap_stored_artifacts(c.c, C.int(storage), C.int(artifact), C.int(other), cbool(send), o)
	})
}

// LockStoredArtifact locks or unlocks a stored artifact against pickup.
func (c *Client) LockStoredArtifact(storage int, artifact int, locked bool, send bool) Outcome {
	return c.act(func(o *C.hslabs_outcome) C.hslabs_result {
		return C.hslabs_lock_stored_artifact(c.c, C.int(storage), C.int(artifact), cbool(locked), cbool(send), o)
	})
}

// SetMinerProgram programs the player's Miner: the sectors (q, r) in the order it clears them.
func (c *Client) SetMinerProgram(miner int, sectors [][2]int, send bool) Outcome {
	flat := make([]C.int, 0, 2*len(sectors)+1)
	for _, s := range sectors {
		flat = append(flat, C.int(s[0]), C.int(s[1]))
	}
	flat = append(flat, 0) // never empty, so &flat[0] is valid
	return c.act(func(o *C.hslabs_outcome) C.hslabs_result {
		return C.hslabs_set_miner_program(c.c, C.int(miner), &flat[0], C.int(len(sectors)), cbool(send), o)
	})
}

// BuyBuilding buys a building of the data type (such as "ShortRangeScanner") at a place, in the game's units; one
// bought in pairs (a warp lane hub) takes its second place too, else second is nil.
func (c *Client) BuyBuilding(buildingType string, at Point, second *Point, send bool) Outcome {
	ct := C.CString(buildingType)
	defer C.free(unsafe.Pointer(ct))
	var pair, sx, sy C.int
	if second != nil {
		pair, sx, sy = 1, C.int(second.X), C.int(second.Y)
	}
	return c.act(func(o *C.hslabs_outcome) C.hslabs_result {
		return C.hslabs_buy_building(c.c, ct, C.int(at.X), C.int(at.Y), pair, sx, sy, cbool(send), o)
	})
}

// DesignsForShip gives the player's saved designs the replace loadout list offers for the ship, as indexes in the
// player's design library, for RefitFromDesign.
func (c *Client) DesignsForShip(ship int) []int {
	var designs [64]C.int
	var n C.int
	_ = run(func() { n = C.hslabs_designs_for_ship(c.c, C.int(ship), &designs[0], C.int(len(designs))) })
	var out []int
	for i := 0; i < int(n) && i < len(designs); i++ {
		out = append(out, int(designs[i]))
	}
	return out
}
