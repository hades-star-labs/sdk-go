package hslabs

/*
#include <hslabs.h>
#include <stdlib.h>
*/
import "C"

import "unsafe"

// The orders: one for each button of the game's UI that sends something, given to Client.Plan or Client.Send.
// docs/actions.md in the SDK lists the button each one matches.

// MoveShip moves a ship of the player's to an object of the star, as the game's move does.
type MoveShip struct {
	Ship        ObjectID
	To          ObjectID // the object it goes to
	DepartLater bool     // in a Red Star, the "depart later" answer
}

func (x MoveShip) call(c *C.hslabs_client, send C.int, o *C.hslabs_outcome) C.hslabs_result {
	return C.hslabs_move_ship(c, C.int(x.Ship), C.int(x.To), cbool(x.DepartLater), send, o)
}

// RemoveLastWaypoint removes the last waypoint of a ship's route.
type RemoveLastWaypoint struct {
	Ship ObjectID
}

func (x RemoveLastWaypoint) call(c *C.hslabs_client, send C.int, o *C.hslabs_outcome) C.hslabs_result {
	return C.hslabs_remove_last_waypoint(c, C.int(x.Ship), send, o)
}

// DepartNow departs a ship now.
type DepartNow struct {
	Ship ObjectID
}

func (x DepartNow) call(c *C.hslabs_client, send C.int, o *C.hslabs_outcome) C.hslabs_result {
	return C.hslabs_depart_now(c, C.int(x.Ship), send, o)
}

// CancelDeparture cancels a ship's departure.
type CancelDeparture struct {
	Ship ObjectID
}

func (x CancelDeparture) call(c *C.hslabs_client, send C.int, o *C.hslabs_outcome) C.hslabs_result {
	return C.hslabs_cancel_departure(c, C.int(x.Ship), send, o)
}

// ActivateModule activates the module in a ship's slot, for a module that takes no target.
type ActivateModule struct {
	Ship ObjectID
	Slot int
}

func (x ActivateModule) call(c *C.hslabs_client, send C.int, o *C.hslabs_outcome) C.hslabs_result {
	return C.hslabs_activate_module(c, C.int(x.Ship), C.int(x.Slot), C.int(None), send, o)
}

// ActivateModuleOn activates the module in a ship's slot on a target: the object or ship picked.
type ActivateModuleOn struct {
	Ship   ObjectID
	Slot   int
	Target ObjectID
}

func (x ActivateModuleOn) call(c *C.hslabs_client, send C.int, o *C.hslabs_outcome) C.hslabs_result {
	return C.hslabs_activate_module(c, C.int(x.Ship), C.int(x.Slot), C.int(x.Target), send, o)
}

// Jump jumps a ship through the gate it is docked at.
type Jump struct {
	Ship   ObjectID
	Follow bool // the jump dialog's toggles
	All    bool
}

func (x Jump) call(c *C.hslabs_client, send C.int, o *C.hslabs_outcome) C.hslabs_result {
	return C.hslabs_jump(c, C.int(x.Ship), cbool(x.Follow), cbool(x.All), send, o)
}

// ScanSector scans a Yellow Star's sector with the scanner the game finds beside it.
type ScanSector struct {
	Sector Hex
}

func (x ScanSector) call(c *C.hslabs_client, send C.int, o *C.hslabs_outcome) C.hslabs_result {
	return C.hslabs_scan_sector(c, C.int(x.Sector.Q), C.int(x.Sector.R), send, o)
}

// ScanSectorWith scans a sector with a given scanner.
type ScanSectorWith struct {
	Scanner ObjectID
	Sector  Hex
}

func (x ScanSectorWith) call(c *C.hslabs_client, send C.int, o *C.hslabs_outcome) C.hslabs_result {
	return C.hslabs_scan_sector_with(c, C.int(x.Scanner), C.int(x.Sector.Q), C.int(x.Sector.R), send, o)
}

// FinishScanNow finishes a scanner's scan at once, for crystals.
type FinishScanNow struct {
	Scanner ObjectID
}

func (x FinishScanNow) call(c *C.hslabs_client, send C.int, o *C.hslabs_outcome) C.hslabs_result {
	return C.hslabs_finish_scan_now(c, C.int(x.Scanner), send, o)
}

// ClaimResearch collects the finished item in a research station's slot.
type ClaimResearch struct {
	Station ObjectID
	Slot    int
}

func (x ClaimResearch) call(c *C.hslabs_client, send C.int, o *C.hslabs_outcome) C.hslabs_result {
	return C.hslabs_claim_research(c, C.int(x.Station), C.int(x.Slot), send, o)
}

// ClaimAllResearch collects every item a research station has finished.
type ClaimAllResearch struct {
	Station ObjectID
}

func (x ClaimAllResearch) call(c *C.hslabs_client, send C.int, o *C.hslabs_outcome) C.hslabs_result {
	return C.hslabs_claim_research(c, C.int(x.Station), C.int(-1), send, o)
}

// FinishResearchNow finishes the research in a slot at once, for crystals.
type FinishResearchNow struct {
	Station ObjectID
	Slot    int
}

func (x FinishResearchNow) call(c *C.hslabs_client, send C.int, o *C.hslabs_outcome) C.hslabs_result {
	return C.hslabs_finish_research_now(c, C.int(x.Station), C.int(x.Slot), send, o)
}

// FinishAllResearchNow finishes every research at once and collects it all, for crystals.
type FinishAllResearchNow struct {
	Station ObjectID
}

func (x FinishAllResearchNow) call(c *C.hslabs_client, send C.int, o *C.hslabs_outcome) C.hslabs_result {
	return C.hslabs_finish_all_research_now(c, C.int(x.Station), send, o)
}

// SalvageResearch salvages the artifact in a slot for credits instead of researching it.
type SalvageResearch struct {
	Station ObjectID
	Slot    int
}

func (x SalvageResearch) call(c *C.hslabs_client, send C.int, o *C.hslabs_outcome) C.hslabs_result {
	return C.hslabs_salvage_research(c, C.int(x.Station), C.int(x.Slot), send, o)
}

// SalvageShipArtifacts salvages for credits every artifact aboard the ships docked at a research station.
type SalvageShipArtifacts struct {
	Station ObjectID
}

func (x SalvageShipArtifacts) call(c *C.hslabs_client, send C.int, o *C.hslabs_outcome) C.hslabs_result {
	return C.hslabs_salvage_ship_artifacts(c, C.int(x.Station), send, o)
}

// SwapResearch swaps the research items in two slots.
type SwapResearch struct {
	Station ObjectID
	Slot    int
	With    int // the other slot
}

func (x SwapResearch) call(c *C.hslabs_client, send C.int, o *C.hslabs_outcome) C.hslabs_result {
	return C.hslabs_swap_research(c, C.int(x.Station), C.int(x.Slot), C.int(x.With), send, o)
}

// LinkWarpLanes links the player's warp lane hub to another of the player's hubs.
type LinkWarpLanes struct {
	Hub ObjectID
	To  ObjectID // the other hub
}

func (x LinkWarpLanes) call(c *C.hslabs_client, send C.int, o *C.hslabs_outcome) C.hslabs_result {
	return C.hslabs_link_warp_lanes(c, C.int(x.Hub), C.int(x.To), send, o)
}

// UnlinkWarpLane unlinks the player's warp lane hub from the hub it is linked to.
type UnlinkWarpLane struct {
	Hub ObjectID
}

func (x UnlinkWarpLane) call(c *C.hslabs_client, send C.int, o *C.hslabs_outcome) C.hslabs_result {
	return C.hslabs_unlink_warp_lane(c, C.int(x.Hub), send, o)
}

// RelinkAllWarpLanes relinks every lapsed warp lane of the star's.
type RelinkAllWarpLanes struct{}

func (RelinkAllWarpLanes) call(c *C.hslabs_client, send C.int, o *C.hslabs_outcome) C.hslabs_result {
	return C.hslabs_relink_all_warp_lanes(c, send, o)
}

// RefitFromDesign refits a ship from one of the designs Client.Designs gives for it.
type RefitFromDesign struct {
	Ship   ObjectID
	Design int // an index in the player's design library
}

func (x RefitFromDesign) call(c *C.hslabs_client, send C.int, o *C.hslabs_outcome) C.hslabs_result {
	return C.hslabs_refit_from_design(c, C.int(x.Ship), C.int(x.Design), send, o)
}

// LinkWeapon links the weapon in a ship's slot (a Chain Ray) to another ship's weapon.
type LinkWeapon struct {
	Ship ObjectID
	Slot int
	To   ObjectID // the ship linked to
}

func (x LinkWeapon) call(c *C.hslabs_client, send C.int, o *C.hslabs_outcome) C.hslabs_result {
	return C.hslabs_link_weapon(c, C.int(x.Ship), C.int(x.Slot), C.int(x.To), send, o)
}

// UnlinkWeapon unlinks the weapon in a ship's slot from the ship it is linked to.
type UnlinkWeapon struct {
	Ship ObjectID
	Slot int
}

func (x UnlinkWeapon) call(c *C.hslabs_client, send C.int, o *C.hslabs_outcome) C.hslabs_result {
	return C.hslabs_unlink_weapon(c, C.int(x.Ship), C.int(x.Slot), send, o)
}

// UpgradeBuilding upgrades a building of the player's a level.
type UpgradeBuilding struct {
	Building ObjectID
}

func (x UpgradeBuilding) call(c *C.hslabs_client, send C.int, o *C.hslabs_outcome) C.hslabs_result {
	return C.hslabs_upgrade_building(c, C.int(x.Building), send, o)
}

// MoveBuilding moves a building of the player's to a place in the star, as its move button and the place picked do,
// for hydrogen.
type MoveBuilding struct {
	Building ObjectID
	To       Point
}

func (x MoveBuilding) call(c *C.hslabs_client, send C.int, o *C.hslabs_outcome) C.hslabs_result {
	return C.hslabs_move_building(c, C.int(x.Building), C.int(x.To.X), C.int(x.To.Y), send, o)
}

// CheckBuildingPlace tells whether the game takes a place for a new building of the data type (such as
// "WarpLaneHub"), as the placement checks each place picked. It checks the place only, not the build list's limits
// that BuyBuilding also checks, and sends nothing; on a forecast it checks the forecast's star. It returns nil when
// the game takes the place, and a *RefusedError with the game's reason when not.
func (c *Client) CheckBuildingPlace(typ string, at Point) error {
	ct := C.CString(typ)
	defer C.free(unsafe.Pointer(ct))
	_, err := c.call(func(o *C.hslabs_outcome) C.hslabs_result {
		return C.hslabs_check_building_place(c.c, ct, C.int(at.X), C.int(at.Y), o)
	})
	return err
}

// RenameShip renames a ship of the player's, as its info dialog's rename does.
type RenameShip struct {
	Ship ObjectID
	Name string
}

func (x RenameShip) call(c *C.hslabs_client, send C.int, o *C.hslabs_outcome) C.hslabs_result {
	cn := C.CString(x.Name)
	defer C.free(unsafe.Pointer(cn))
	return C.hslabs_rename_ship(c, C.int(x.Ship), cn, send, o)
}

// RenameObject renames a planet or building of the player's, as its info dialog's rename does.
type RenameObject struct {
	Object ObjectID
	Name   string
}

func (x RenameObject) call(c *C.hslabs_client, send C.int, o *C.hslabs_outcome) C.hslabs_result {
	cn := C.CString(x.Name)
	defer C.free(unsafe.Pointer(cn))
	return C.hslabs_rename_object(c, C.int(x.Object), cn, send, o)
}

// DisbandShip disbands a ship of the player's, as its info dialog's abandon button does: the ship is gone.
type DisbandShip struct {
	Ship ObjectID
}

func (x DisbandShip) call(c *C.hslabs_client, send C.int, o *C.hslabs_outcome) C.hslabs_result {
	return C.hslabs_disband_ship(c, C.int(x.Ship), send, o)
}

// SetModuleAutoActivate switches the auto-activation of the module in a slot of a ship of the player's on or off, as
// the ship's info dialog's checkbox does; the dialog offers it for Stealth and Vengeance.
type SetModuleAutoActivate struct {
	Ship ObjectID
	Slot int
	On   bool
}

func (x SetModuleAutoActivate) call(c *C.hslabs_client, send C.int, o *C.hslabs_outcome) C.hslabs_result {
	return C.hslabs_set_module_auto_activate(c, C.int(x.Ship), C.int(x.Slot), cbool(x.On), send, o)
}

// ModuleForm is the form of a module to install, as the add-module list item's quantum buttons pick it.
type ModuleForm int

// The forms of a module.
const (
	ModulePlain ModuleForm = iota // the module itself
	ModuleDark                    // its dark quantum form
	ModuleLight                   // its light quantum form
)

// InstallModule installs a module of the data type (such as "Stealth") in a slot of a ship of the player's, at the
// level the player has it, in the form asked, as the ship upgrade dialog's add-module list does. An empty Module
// takes the slot's module out (not a weapon).
type InstallModule struct {
	Ship   ObjectID
	Slot   int
	Module string
	Form   ModuleForm
}

func (x InstallModule) call(c *C.hslabs_client, send C.int, o *C.hslabs_outcome) C.hslabs_result {
	cm := C.CString(x.Module)
	defer C.free(unsafe.Pointer(cm))
	return C.hslabs_install_module(c, C.int(x.Ship), C.int(x.Slot), cm, C.hslabs_module_form(x.Form), send, o)
}

// SwapModules swaps the modules of two slots of a ship of the player's, as dragging one slot onto the other in the
// ship upgrade dialog does. The slots must be of the same kind, and one at least filled.
type SwapModules struct {
	Ship        ObjectID
	Slot, Other int
}

func (x SwapModules) call(c *C.hslabs_client, send C.int, o *C.hslabs_outcome) C.hslabs_result {
	return C.hslabs_swap_modules(c, C.int(x.Ship), C.int(x.Slot), C.int(x.Other), send, o)
}

// NoDesign builds a ship without a saved design.
const NoDesign = -1

// BuildShip builds a ship of the data type (such as "Transport") at the player's shipyard, at the level researched,
// for credits, as the build list's item does. Design is an index into the player's saved designs to build it fitted
// to, or NoDesign.
type BuildShip struct {
	Ship   string
	Design int
}

func (x BuildShip) call(c *C.hslabs_client, send C.int, o *C.hslabs_outcome) C.hslabs_result {
	cs := C.CString(x.Ship)
	defer C.free(unsafe.Pointer(cs))
	return C.hslabs_build_ship(c, cs, C.int(x.Design), send, o)
}

// CustomizePlanet gives a planet of the player's the look Appearance (an index into its type's looks), as the
// customise screen's apply button does, for the crystals the game asks (none for a look unlocked).
type CustomizePlanet struct {
	Planet     ObjectID
	Appearance int
}

func (x CustomizePlanet) call(c *C.hslabs_client, send C.int, o *C.hslabs_outcome) C.hslabs_result {
	return C.hslabs_customize_planet(c, C.int(x.Planet), C.int(x.Appearance), send, o)
}

// CustomizeStar gives the player's star the look Appearance (an index into the Yellow Star's looks), as the customise
// screen's apply button does; its own look again is free and puts it back from a Platinum look.
type CustomizeStar struct {
	Appearance int
}

func (x CustomizeStar) call(c *C.hslabs_client, send C.int, o *C.hslabs_outcome) C.hslabs_result {
	return C.hslabs_customize_star(c, C.int(x.Appearance), send, o)
}

// RushQuantumStarReveal rushes the Quantum Star's dark reveal by Hours (1, 8 or 24), as its status page's rush buttons
// do between flare-ups, for crystals.
type RushQuantumStarReveal struct {
	Hours int
}

func (x RushQuantumStarReveal) call(c *C.hslabs_client, send C.int, o *C.hslabs_outcome) C.hslabs_result {
	return C.hslabs_rush_quantum_star_reveal(c, C.int(x.Hours), send, o)
}

// RefreshQuantumStarShip refreshes a ship of the player's docked at their gate in the Quantum Star in a flare-up (its
// hull and the modules used there), as its refresh button does, for the hydrogen a jump there costs.
type RefreshQuantumStarShip struct {
	Ship ObjectID
}

func (x RefreshQuantumStarShip) call(c *C.hslabs_client, send C.int, o *C.hslabs_outcome) C.hslabs_result {
	return C.hslabs_refresh_quantum_star_ship(c, C.int(x.Ship), send, o)
}

// RelayOwnLevel teleports at the Shipment Relay's own bonus level.
const RelayOwnLevel = -1

// ActivateShipmentRelay teleports the shipments in a sector with the player's Shipment Relay, as its activate button,
// the sector picked and the relay dialog do, at a bonus Level from 0 to the relay's own (or RelayOwnLevel), for the
// hydrogen the game asks per shipment.
type ActivateShipmentRelay struct {
	Sector Hex
	Level  int
}

func (x ActivateShipmentRelay) call(c *C.hslabs_client, send C.int, o *C.hslabs_outcome) C.hslabs_result {
	return C.hslabs_activate_shipment_relay(c, C.int(x.Sector.Q), C.int(x.Sector.R), C.int(x.Level), send, o)
}

// ActivateStarHarvester starts the player's Star Harvester, as its button does; free.
type ActivateStarHarvester struct{}

func (ActivateStarHarvester) call(c *C.hslabs_client, send C.int, o *C.hslabs_outcome) C.hslabs_result {
	return C.hslabs_activate_star_harvester(c, send, o)
}

// SetProjectileWaypoint sends the rocket fired by the player's Ship on to the object To, as the rocket's add-waypoint
// button and the place picked do; free. Only a Delta Rocket takes a waypoint, once.
type SetProjectileWaypoint struct {
	Ship ObjectID
	To   ObjectID
}

func (x SetProjectileWaypoint) call(c *C.hslabs_client, send C.int, o *C.hslabs_outcome) C.hslabs_result {
	return C.hslabs_set_projectile_waypoint(c, C.int(x.Ship), C.int(x.To), send, o)
}

// ArtifactPermission is a diplomacy permission of the player's star.
type ArtifactPermission int

// The diplomacy panel's switches.
const (
	PermissionPickUp  ArtifactPermission = iota // other players picking up artifacts in the star
	PermissionDropOff                           // other players dropping artifacts off in it
)

// SetArtifactPermission switches a diplomacy permission of the player's star to Allow, as a switch in the diplomacy
// panel of Contact, a player the player has relations with, does; free.
type SetArtifactPermission struct {
	Contact    PlayerID
	Permission ArtifactPermission
	Allow      bool
}

func (x SetArtifactPermission) call(c *C.hslabs_client, send C.int, o *C.hslabs_outcome) C.hslabs_result {
	return C.hslabs_set_artifact_permission(c, C.int64_t(x.Contact), C.hslabs_artifact_permission(x.Permission),
		cbool(x.Allow), send, o)
}

// ColonizePlanet colonises a planet in the player's own Yellow Star, as its colonise button does, for credits. A
// ship of the player's must be docked at it.
type ColonizePlanet struct {
	Planet ObjectID
}

func (x ColonizePlanet) call(c *C.hslabs_client, send C.int, o *C.hslabs_outcome) C.hslabs_result {
	return C.hslabs_colonize_planet(c, C.int(x.Planet), send, o)
}

// UpgradePlanet upgrades a planet of the player's a level, as its upgrade button does, for credits.
type UpgradePlanet struct {
	Planet ObjectID
}

func (x UpgradePlanet) call(c *C.hslabs_client, send C.int, o *C.hslabs_outcome) C.hslabs_result {
	return C.hslabs_upgrade_planet(c, C.int(x.Planet), send, o)
}

// FinishPlanetUpgradeNow finishes the colonising or upgrade of a planet of the player's at once, as its finish now
// button does, for crystals.
type FinishPlanetUpgradeNow struct {
	Planet ObjectID
}

func (x FinishPlanetUpgradeNow) call(c *C.hslabs_client, send C.int, o *C.hslabs_outcome) C.hslabs_result {
	return C.hslabs_finish_planet_upgrade_now(c, C.int(x.Planet), send, o)
}

// FinishConstructionNow finishes the construction or upgrade of a building of the player's at once, for crystals.
type FinishConstructionNow struct {
	Building ObjectID
}

func (x FinishConstructionNow) call(c *C.hslabs_client, send C.int, o *C.hslabs_outcome) C.hslabs_result {
	return C.hslabs_finish_construction_now(c, C.int(x.Building), send, o)
}

// CancelConstruction cancels the construction of a building of the player's; the game refunds part of its cost.
type CancelConstruction struct {
	Building ObjectID
}

func (x CancelConstruction) call(c *C.hslabs_client, send C.int, o *C.hslabs_outcome) C.hslabs_result {
	return C.hslabs_cancel_construction(c, C.int(x.Building), send, o)
}

// RepairShipNow repairs a ship of the player's at once, for crystals.
type RepairShipNow struct {
	Ship ObjectID
}

func (x RepairShipNow) call(c *C.hslabs_client, send C.int, o *C.hslabs_outcome) C.hslabs_result {
	return C.hslabs_repair_ship_now(c, C.int(x.Ship), send, o)
}

// LoadShipment loads a shipment offered where a transport is docked.
type LoadShipment struct {
	Transport ObjectID
	Shipment  ShipmentID
}

func (x LoadShipment) call(c *C.hslabs_client, send C.int, o *C.hslabs_outcome) C.hslabs_result {
	return C.hslabs_load_shipment(c, C.int(x.Transport), C.int(x.Shipment), send, o)
}

// UnloadShipment unloads a shipment a transport carries.
type UnloadShipment struct {
	Transport ObjectID
	Shipment  ShipmentID
}

func (x UnloadShipment) call(c *C.hslabs_client, send C.int, o *C.hslabs_outcome) C.hslabs_result {
	return C.hslabs_unload_shipment(c, C.int(x.Transport), C.int(x.Shipment), send, o)
}

// LoadAllShipments is the trade dialog's Load All, in the dialog's sort order.
type LoadAllShipments struct {
	Transport ObjectID
	Sort      ShipmentSort
}

func (x LoadAllShipments) call(c *C.hslabs_client, send C.int, o *C.hslabs_outcome) C.hslabs_result {
	return C.hslabs_load_all_shipments(c, C.int(x.Transport), C.hslabs_shipment_sort(x.Sort), send, o)
}

// LoadSimilarShipments is the trade dialog's Load Similar, in the dialog's sort order.
type LoadSimilarShipments struct {
	Transport ObjectID
	Sort      ShipmentSort
}

func (x LoadSimilarShipments) call(c *C.hslabs_client, send C.int, o *C.hslabs_outcome) C.hslabs_result {
	return C.hslabs_load_similar_shipments(c, C.int(x.Transport), C.hslabs_shipment_sort(x.Sort), send, o)
}

// UnloadAllShipments is the trade dialog's Unload All.
type UnloadAllShipments struct {
	Transport ObjectID
}

func (x UnloadAllShipments) call(c *C.hslabs_client, send C.int, o *C.hslabs_outcome) C.hslabs_result {
	return C.hslabs_unload_all_shipments(c, C.int(x.Transport), send, o)
}

// LoadArtifact loads an artifact stored at a Quantum Star gate or an Artifact Storage Station onto the first transport docked there the dialog offers.
type LoadArtifact struct {
	Storage  ObjectID
	Artifact ShipmentID
}

func (x LoadArtifact) call(c *C.hslabs_client, send C.int, o *C.hslabs_outcome) C.hslabs_result {
	return C.hslabs_load_artifact(c, C.int(x.Storage), C.int(x.Artifact), C.int(None), send, o)
}

// LoadArtifactOnto loads a stored artifact onto a given transport docked at the storage.
type LoadArtifactOnto struct {
	Storage   ObjectID
	Artifact  ShipmentID
	Transport ObjectID
}

func (x LoadArtifactOnto) call(c *C.hslabs_client, send C.int, o *C.hslabs_outcome) C.hslabs_result {
	return C.hslabs_load_artifact(c, C.int(x.Storage), C.int(x.Artifact), C.int(x.Transport), send, o)
}

// UnloadArtifact unloads an artifact into the storage from the first docked transport the dialog offers.
type UnloadArtifact struct {
	Storage  ObjectID
	Artifact ShipmentID
}

func (x UnloadArtifact) call(c *C.hslabs_client, send C.int, o *C.hslabs_outcome) C.hslabs_result {
	return C.hslabs_unload_artifact(c, C.int(x.Storage), C.int(x.Artifact), C.int(None), send, o)
}

// UnloadArtifactFrom unloads an artifact into the storage from a given docked transport.
type UnloadArtifactFrom struct {
	Storage   ObjectID
	Artifact  ShipmentID
	Transport ObjectID
}

func (x UnloadArtifactFrom) call(c *C.hslabs_client, send C.int, o *C.hslabs_outcome) C.hslabs_result {
	return C.hslabs_unload_artifact(c, C.int(x.Storage), C.int(x.Artifact), C.int(x.Transport), send, o)
}

// DepositTransferHydrogen deposits hydrogen at the player's own station for Quantum Transfer, the amount the dialog offers.
type DepositTransferHydrogen struct {
	Station ObjectID
}

func (x DepositTransferHydrogen) call(c *C.hslabs_client, send C.int, o *C.hslabs_outcome) C.hslabs_result {
	return C.hslabs_deposit_transfer_hydrogen(c, C.int(x.Station), send, o)
}

// SetQuantumTransfer turns Quantum Transfer on or off at the player's own station.
type SetQuantumTransfer struct {
	Station ObjectID
	On      bool
}

func (x SetQuantumTransfer) call(c *C.hslabs_client, send C.int, o *C.hslabs_outcome) C.hslabs_result {
	return C.hslabs_set_quantum_transfer(c, C.int(x.Station), cbool(x.On), send, o)
}

// SwapStoredArtifacts swaps the places of two artifacts stored in the storage the player manages, as dragging one onto the other does.
type SwapStoredArtifacts struct {
	Storage  ObjectID
	Artifact ShipmentID
	With     ShipmentID // the other artifact
}

func (x SwapStoredArtifacts) call(c *C.hslabs_client, send C.int, o *C.hslabs_outcome) C.hslabs_result {
	return C.hslabs_swap_stored_artifacts(c, C.int(x.Storage), C.int(x.Artifact), C.int(x.With), send, o)
}

// LockStoredArtifact locks or unlocks a stored artifact against pickup.
type LockStoredArtifact struct {
	Storage  ObjectID
	Artifact ShipmentID
	Locked   bool
}

func (x LockStoredArtifact) call(c *C.hslabs_client, send C.int, o *C.hslabs_outcome) C.hslabs_result {
	return C.hslabs_lock_stored_artifact(c, C.int(x.Storage), C.int(x.Artifact), cbool(x.Locked), send, o)
}

// VisitStar visits a star, as the game's star map does: the client leaves the star it is in and opens the other. Step until Client.State shows the new star, then read it.
type VisitStar struct {
	Star StarID
}

func (x VisitStar) call(c *C.hslabs_client, send C.int, o *C.hslabs_outcome) C.hslabs_result {
	return C.hslabs_visit_star(c, C.int64_t(x.Star), send, o)
}

// AskForStarStatus asks the server for the corporation's star status, as the game's White Star screen does: the
// Quantum Star's id and the White Stars it is in, which Client.State then gives.
type AskForStarStatus struct{}

func (x AskForStarStatus) call(c *C.hslabs_client, send C.int, o *C.hslabs_outcome) C.hslabs_result {
	return C.hslabs_ask_star_status(c, send, o)
}

// AskForHeldOrders asks the server for the orders the corporation holds for later ticks of one of its White Stars, as
// the game's time machine does; Client.HeldOrders then gives them.
type AskForHeldOrders struct {
	Star StarID
}

func (x AskForHeldOrders) call(c *C.hslabs_client, send C.int, o *C.hslabs_outcome) C.hslabs_result {
	return C.hslabs_ask_held_orders(c, C.int64_t(x.Star), send, o)
}

// AskForMembers asks the server for a corporation's member list, as the corporation screen does; Client.MemberLevels
// then gives each member's Red Star level.
type AskForMembers struct {
	Corporation int64
}

func (x AskForMembers) call(c *C.hslabs_client, send C.int, o *C.hslabs_outcome) C.hslabs_result {
	return C.hslabs_ask_members(c, C.int64_t(x.Corporation), send, o)
}

// SetMinerProgram programs a Miner of the player's: the sectors in the order it clears them.
type SetMinerProgram struct {
	Miner   ObjectID
	Sectors []Hex
}

func (x SetMinerProgram) call(c *C.hslabs_client, send C.int, o *C.hslabs_outcome) C.hslabs_result {
	flat := make([]C.int, 0, 2*len(x.Sectors)+1)
	for _, s := range x.Sectors {
		flat = append(flat, C.int(s.Q), C.int(s.R))
	}
	flat = append(flat, 0) // never empty, so &flat[0] is valid
	return C.hslabs_set_miner_program(c, C.int(x.Miner), &flat[0], C.int(len(x.Sectors)), send, o)
}

// BuyBuilding buys a building, by its data type (such as "ShortRangeScanner"), at a place.
type BuyBuilding struct {
	Type string
	At   Point
}

func (x BuyBuilding) call(c *C.hslabs_client, send C.int, o *C.hslabs_outcome) C.hslabs_result {
	ct := C.CString(x.Type)
	defer C.free(unsafe.Pointer(ct))
	return C.hslabs_buy_building(c, ct, C.int(x.At.X), C.int(x.At.Y), 0, 0, 0, send, o)
}

// BuyBuildingPair buys a building bought in pairs, such as a warp lane hub, at its two places.
type BuyBuildingPair struct {
	Type   string
	At     Point
	Second Point // the pair's second place
}

func (x BuyBuildingPair) call(c *C.hslabs_client, send C.int, o *C.hslabs_outcome) C.hslabs_result {
	ct := C.CString(x.Type)
	defer C.free(unsafe.Pointer(ct))
	return C.hslabs_buy_building(c, ct, C.int(x.At.X), C.int(x.At.Y), 1, C.int(x.Second.X), C.int(x.Second.Y), send, o)
}

// ChatPage is one of the chat window's pages.
type ChatPage int

// The chat window's pages.
const (
	ChatStarSystem  ChatPage = iota // the star system the client is in
	ChatCorporation                 // the player's corporation
)

// SendChat sends a chat line to a page, as the chat window's send button does: trimmed, and refused when empty, too
// long, to a star whose chat the window keeps closed to the player, or to the corporation page with no corporation.
// Free.
type SendChat struct {
	Page ChatPage
	Text string
}

func (x SendChat) call(c *C.hslabs_client, send C.int, o *C.hslabs_outcome) C.hslabs_result {
	ct := C.CString(x.Text)
	defer C.free(unsafe.Pointer(ct))
	return C.hslabs_send_chat(c, C.hslabs_chat_page(x.Page), ct, send, o)
}
