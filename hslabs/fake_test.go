//go:build hslabsfake

package hslabs

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// The package's own copying, against the stand-in library (make test-fake): each order's fields reach the C function
// in its order, and each C view field reaches its Go field.

func openFake(t *testing.T) *Client {
	t.Helper()
	fakeAnswer(resultOK, "", "")
	client, err := Open("state")
	if err != nil {
		t.Fatalf("Open = %v, want nil", err)
	}
	t.Cleanup(client.Close)
	return client
}

func TestEachOrderPassesItsFieldsInTheCAPIsOrder(t *testing.T) {
	client := openFake(t)
	for _, tc := range []struct {
		order Order
		name  string
		args  []int64
		text  string
	}{
		{MoveShip{Ship: 11, To: 12, DepartLater: true}, "move_ship", []int64{11, 12, 1}, ""},
		{RemoveLastWaypoint{Ship: 13}, "remove_last_waypoint", []int64{13}, ""},
		{DepartNow{Ship: 14}, "depart_now", []int64{14}, ""},
		{CancelDeparture{Ship: 15}, "cancel_departure", []int64{15}, ""},
		{ActivateModule{Ship: 16, Slot: 17}, "activate_module", []int64{16, 17, -1}, ""},
		{ActivateModuleOn{Ship: 16, Slot: 17, Target: 18}, "activate_module", []int64{16, 17, 18}, ""},
		{Jump{Ship: 19, Follow: true}, "jump", []int64{19, 1, 0}, ""},
		{Jump{Ship: 19, All: true}, "jump", []int64{19, 0, 1}, ""},
		{ScanSector{Sector: Hex{Q: 20, R: 21}}, "scan_sector", []int64{20, 21}, ""},
		{ScanSectorWith{Scanner: 22, Sector: Hex{Q: 23, R: 24}}, "scan_sector_with", []int64{22, 23, 24}, ""},
		{FinishScanNow{Scanner: 25}, "finish_scan_now", []int64{25}, ""},
		{ClaimResearch{Station: 26, Slot: 27}, "claim_research", []int64{26, 27}, ""},
		{ClaimAllResearch{Station: 28}, "claim_research", []int64{28, -1}, ""},
		{FinishResearchNow{Station: 29, Slot: 30}, "finish_research_now", []int64{29, 30}, ""},
		{FinishAllResearchNow{Station: 31}, "finish_all_research_now", []int64{31}, ""},
		{SalvageResearch{Station: 32, Slot: 33}, "salvage_research", []int64{32, 33}, ""},
		{SalvageShipArtifacts{Station: 34}, "salvage_ship_artifacts", []int64{34}, ""},
		{SwapResearch{Station: 35, Slot: 36, With: 37}, "swap_research", []int64{35, 36, 37}, ""},
		{LinkWarpLanes{Hub: 38, To: 39}, "link_warp_lanes", []int64{38, 39}, ""},
		{UnlinkWarpLane{Hub: 40}, "unlink_warp_lane", []int64{40}, ""},
		{RelinkAllWarpLanes{}, "relink_all_warp_lanes", nil, ""},
		{RefitFromDesign{Ship: 41, Design: 42}, "refit_from_design", []int64{41, 42}, ""},
		{LinkWeapon{Ship: 43, Slot: 44, To: 45}, "link_weapon", []int64{43, 44, 45}, ""},
		{UnlinkWeapon{Ship: 46, Slot: 47}, "unlink_weapon", []int64{46, 47}, ""},
		{UpgradeBuilding{Building: 48}, "upgrade_building", []int64{48}, ""},
		{FinishConstructionNow{Building: 49}, "finish_construction_now", []int64{49}, ""},
		{CancelConstruction{Building: 50}, "cancel_construction", []int64{50}, ""},
		{RepairShipNow{Ship: 51}, "repair_ship_now", []int64{51}, ""},
		{LoadShipment{Transport: 52, Shipment: 53}, "load_shipment", []int64{52, 53}, ""},
		{UnloadShipment{Transport: 54, Shipment: 55}, "unload_shipment", []int64{54, 55}, ""},
		{LoadAllShipments{Transport: 56, Sort: SortRewardDescending}, "load_all_shipments", []int64{56, 3}, ""},
		{LoadSimilarShipments{Transport: 57, Sort: SortDistanceDescending}, "load_similar_shipments", []int64{57, 1}, ""},
		{UnloadAllShipments{Transport: 58}, "unload_all_shipments", []int64{58}, ""},
		{LoadArtifact{Storage: 59, Artifact: 60}, "load_artifact", []int64{59, 60, -1}, ""},
		{LoadArtifactOnto{Storage: 61, Artifact: 62, Transport: 63}, "load_artifact", []int64{61, 62, 63}, ""},
		{UnloadArtifact{Storage: 64, Artifact: 65}, "unload_artifact", []int64{64, 65, -1}, ""},
		{UnloadArtifactFrom{Storage: 66, Artifact: 67, Transport: 68}, "unload_artifact", []int64{66, 67, 68}, ""},
		{DepositTransferHydrogen{Station: 69}, "deposit_transfer_hydrogen", []int64{69}, ""},
		{SetQuantumTransfer{Station: 70, On: true}, "set_quantum_transfer", []int64{70, 1}, ""},
		{SwapStoredArtifacts{Storage: 71, Artifact: 72, With: 73}, "swap_stored_artifacts", []int64{71, 72, 73}, ""},
		{LockStoredArtifact{Storage: 74, Artifact: 75, Locked: true}, "lock_stored_artifact", []int64{74, 75, 1}, ""},
		{VisitStar{Star: 9000000001}, "visit_star", []int64{9000000001}, ""},
		{AskForHeldOrders{Star: 9000000002}, "ask_held_orders", []int64{9000000002}, ""},
		{AskForMembers{Corporation: 9000000003}, "ask_members", []int64{9000000003}, ""},
		{SetMinerProgram{Miner: 76, Sectors: []Hex{{77, 78}, {79, 80}}}, "set_miner_program", []int64{76, 2, 77, 78, 79, 80}, ""},
		{SetMinerProgram{Miner: 76}, "set_miner_program", []int64{76, 0}, ""},
		{BuyBuilding{Type: "ShortRangeScanner", At: Point{81, 82}}, "buy_building", []int64{81, 82, 0, 0, 0}, "ShortRangeScanner"},
		{BuyBuildingPair{Type: "WarpLaneHub", At: Point{83, 84}, Second: Point{85, 86}}, "buy_building", []int64{83, 84, 1, 85, 86}, "WarpLaneHub"},
		{MoveBuilding{Building: 87, To: Point{88, 89}}, "move_building", []int64{87, 88, 89}, ""},
		{ColonizePlanet{Planet: 92}, "colonize_planet", []int64{92}, ""},
		{RenameShip{Ship: 95, Name: "Pathfinder"}, "rename_ship", []int64{95}, "Pathfinder"},
		{SendChat{Page: ChatCorporation, Text: "hello all"}, "send_chat", []int64{1}, "hello all"},
		{RenameObject{Object: 96, Name: "New Haven"}, "rename_object", []int64{96}, "New Haven"},
		{DisbandShip{Ship: 97}, "disband_ship", []int64{97}, ""},
		{SetModuleAutoActivate{Ship: 98, Slot: 2, On: true}, "set_module_auto_activate", []int64{98, 2, 1}, ""},
		{InstallModule{Ship: 99, Slot: 3, Module: "Stealth", Form: ModuleDark}, "install_module", []int64{99, 3, 1}, "Stealth"},
		{InstallModule{Ship: 99, Slot: 4}, "install_module", []int64{99, 4, 0}, ""},
		{SwapModules{Ship: 99, Slot: 1, Other: 2}, "swap_modules", []int64{99, 1, 2}, ""},
		{BuildShip{Ship: "Transport", Design: NoDesign}, "build_ship", []int64{-1}, "Transport"},
		{BuildShip{Ship: "Miner", Design: 2}, "build_ship", []int64{2}, "Miner"},
		{CustomizePlanet{Planet: 91, Appearance: 3}, "customize_planet", []int64{91, 3}, ""},
		{CustomizeStar{Appearance: 2}, "customize_star", []int64{2}, ""},
		{RushQuantumStarReveal{Hours: 8}, "rush_quantum_star_reveal", []int64{8}, ""},
		{RefreshQuantumStarShip{Ship: 97}, "refresh_quantum_star_ship", []int64{97}, ""},
		{ActivateShipmentRelay{Sector: Hex{Q: 2, R: -1}, Level: RelayOwnLevel}, "activate_shipment_relay", []int64{2, -1, -1}, ""},
		{ActivateStarHarvester{}, "activate_star_harvester", nil, ""},
		{SetProjectileWaypoint{Ship: 4, To: 7}, "set_projectile_waypoint", []int64{4, 7}, ""},
		{SetArtifactPermission{Contact: 9, Permission: PermissionDropOff, Allow: true}, "set_artifact_permission", []int64{9, 1, 1}, ""},
		{UpgradePlanet{Planet: 93}, "upgrade_planet", []int64{93}, ""},
		{FinishPlanetUpgradeNow{Planet: 94}, "finish_planet_upgrade_now", []int64{94}, ""},
	} {
		for _, send := range []bool{false, true} {
			var err error
			if send {
				_, err = client.Send(tc.order)
			} else {
				_, err = client.Plan(tc.order)
			}
			if err != nil {
				t.Errorf("%T (send %v) = %v, want nil", tc.order, send, err)
			}
			got := fakeLast()
			want := fakeCall{name: tc.name, args: tc.args, text: tc.text, send: send}
			if got.name != want.name || !slices.Equal(got.args, want.args) || got.text != want.text || got.send != want.send {
				t.Errorf("%+v (send %v): got %+v, want %+v", tc.order, send, got, want)
			}
		}
	}
}

func TestAnOutcomeCopiesEachField(t *testing.T) {
	client := openFake(t)
	got, err := client.Plan(Jump{Ship: 1})
	if err != nil {
		t.Fatalf("Plan = %v, want nil", err)
	}
	want := Outcome{
		HydrogenFP3: 1001, Ships: 1002, VisitsTarget: true, TargetStar: 1003, Credits: 1004, Crystals: 1005,
		Seconds: 1006, Scanner: 1007, Shipments: 1008, Command: "FakeCommand",
	}
	if got != want {
		t.Errorf("outcome = %+v, want %+v", got, want)
	}
}

func TestEachResultGivesItsError(t *testing.T) {
	client := openFake(t)
	defer fakeAnswer(resultOK, "", "")
	for _, tc := range []struct {
		r    result
		want error
	}{
		{resultNotFound, ErrNotFound},
		{resultNoStar, ErrNoStar},
		{resultNotSent, ErrNotSent},
	} {
		fakeAnswer(tc.r, "why", "")
		if _, err := client.Send(DepartNow{Ship: 1}); !errors.Is(err, tc.want) {
			t.Errorf("Send with result %d = %v, want %v", tc.r, err, tc.want)
		}
	}
	fakeAnswer(resultRefused, "not enough hydrogen", "TID_NOT_ENOUGH")
	_, err := client.Plan(DepartNow{Ship: 1})
	var refused *RefusedError
	if !errors.As(err, &refused) || refused.Reason != "not enough hydrogen" || refused.ReasonID != "TID_NOT_ENOUGH" {
		t.Errorf("Plan refused = %v, want a *RefusedError with the reason and its id", err)
	}
	fakeAnswer(resultNotFound, "", "")
	if err := client.Connect(); !errors.Is(err, ErrNoAccount) {
		t.Errorf("Connect with no account = %v, want ErrNoAccount", err)
	}
	fakeAnswer(resultNoStar, "", "")
	if _, err := client.ReadStar(); !errors.Is(err, ErrNoStar) {
		t.Errorf("ReadStar in no star = %v, want ErrNoStar", err)
	}
	if _, err := client.Counter(); !errors.Is(err, ErrNoStar) {
		t.Errorf("Counter in no star = %v, want ErrNoStar", err)
	}
}

func TestMovePathGivesTheHubsInOrder(t *testing.T) {
	client := openFake(t)
	got, err := client.MovePath(333, 850)
	if err != nil || !slices.Equal(got, []ObjectID{865, 850}) {
		t.Errorf("MovePath(333, 850) = %v, %v, want [865 850]", got, err)
	}
	var refused *RefusedError
	if _, err := client.MovePath(1, 2); !errors.As(err, &refused) {
		t.Errorf("MovePath with no move = %v, want a *RefusedError", err)
	}
}

func TestLegGivesTheHubsAndDistances(t *testing.T) {
	client := openFake(t)
	got, err := client.Leg(333, 850)
	want := &Leg{Hubs: []ObjectID{865, 850}, Distance: 7001, Straight: 7002, CrossesUnexplored: true}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("Leg(333, 850) = %+v, %v, want %+v", got, err, want)
	}
	if _, err := client.Leg(1, 2); !errors.Is(err, ErrNotFound) {
		t.Errorf("Leg between no objects = %v, want ErrNotFound", err)
	}
}

func TestCheckBuildingPlacePassesTheTypeAndPlace(t *testing.T) {
	client := openFake(t)
	if err := client.CheckBuildingPlace("WarpLaneHub", Point{90, 91}); err != nil {
		t.Errorf("CheckBuildingPlace = %v, want nil", err)
	}
	if last := fakeLast(); last.name != "check_building_place" || last.text != "WarpLaneHub" ||
		!slices.Equal(last.args, []int64{90, 91}) {
		t.Errorf("CheckBuildingPlace called %+v, want check_building_place WarpLaneHub [90 91]", last)
	}
	fakeAnswer(resultRefused, "too close", "TID_HUD_PLACE_LOCATION_INVALID_TOO_CLOSE")
	var refused *RefusedError
	if err := client.CheckBuildingPlace("WarpLaneHub", Point{90, 91}); !errors.As(err, &refused) ||
		refused.ReasonID != "TID_HUD_PLACE_LOCATION_INVALID_TOO_CLOSE" {
		t.Errorf("CheckBuildingPlace refused = %v, want a *RefusedError with the game's id", err)
	}
}

func TestSectorAtGivesTheGridsSector(t *testing.T) {
	client := openFake(t)
	if got, err := client.SectorAt(Point{2000, -1000}); err != nil || got != (Hex{2, -1}) {
		t.Errorf("SectorAt(2000, -1000) = %v, %v, want {2 -1}", got, err)
	}
	if _, err := client.SectorAt(Point{-1, 0}); !errors.Is(err, ErrNotFound) {
		t.Errorf("SectorAt outside the grid = %v, want ErrNotFound", err)
	}
}

func TestDroneSectorsGivesTheReachInOrder(t *testing.T) {
	client := openFake(t)
	got, err := client.DroneSectors(Hex{1, -1})
	if err != nil || !slices.Equal(got, []Hex{{1, -1}, {0, 0}}) {
		t.Errorf("DroneSectors({1 -1}) = %v, %v, want [{1 -1} {0 0}]", got, err)
	}
	if _, err := client.DroneSectors(Hex{9, 9}); !errors.Is(err, ErrNotFound) {
		t.Errorf("DroneSectors of no sector = %v, want ErrNotFound", err)
	}
}

func TestDesignHoldGivesTheHoldInTheDesign(t *testing.T) {
	client := openFake(t)
	if got, err := client.DesignHold(333, 2); err != nil || got != 7 {
		t.Errorf("DesignHold(333, 2) = %d, %v, want 7", got, err)
	}
	if _, err := client.DesignHold(333, 9); !errors.Is(err, ErrNotFound) {
		t.Errorf("DesignHold of no design = %v, want ErrNotFound", err)
	}
}

func TestCrystalsForSecondsGivesTheLibrarysPrice(t *testing.T) {
	client := openFake(t)
	if got, err := client.CrystalsForSeconds(600); err != nil || got != 11 {
		t.Errorf("CrystalsForSeconds(600) = %d, %v, want 11", got, err)
	}
}

func TestCrystalsForSecondsReadsTheTablesOnceAClientHasLoadedThem(t *testing.T) {
	openFake(t).Close()
	if got, err := CrystalsForSeconds(600); err != nil || got != 11 {
		t.Errorf("CrystalsForSeconds(600) = %d, %v, want 11", got, err)
	}
}

func TestTablesChecksumGivesTheLibrarysDigits(t *testing.T) {
	client := openFake(t)
	if got, err := client.TablesChecksum(); err != nil || got != "0123456789abcdef0123456789abcdef" {
		t.Errorf("TablesChecksum() = %q, %v", got, err)
	}
}

func TestCounterReadsTheCounterAlone(t *testing.T) {
	client := openFake(t)
	if got, err := client.Counter(); err != nil || got != 5001 {
		t.Errorf("Counter = %d, %v, want 5001", got, err)
	}
}

func TestReadStarCopiesEveryField(t *testing.T) {
	client := openFake(t)
	got, err := client.ReadStar()
	if err != nil {
		t.Fatalf("ReadStar = %v, want nil", err)
	}
	shipment := func(base int) Shipment {
		return Shipment{
			ID: ShipmentID(base), Destination: ObjectID(base + 1), Reward: base + 2, Slots: base + 3,
			Relic: true, ArtifactLevel: base + 4, PickupRestrictedTo: PlayerID(base + 5), ResourceType: base + 6,
			PaidCrystal: true, EverBoosted: true, ArtifactSlotType: base + 7, ArtifactSlotTypeName: "Weapon",
			ArtifactCreditReward: base + 8, ArtifactResearchSeconds: base + 9, ArtifactYield: base + 10,
			QuantumArtifact: true, QuantumBoosted: true, QuantumCredits: base + 11, Origin: PlayerID(base + 12),
		}
	}
	researched := shipment(5732)
	level, hydrogen, hydrogenFP3 := 5740, 5755, 5755123
	info := func(base int) PlayerInfo {
		return PlayerInfo{ID: PlayerID(base), Name: fmt.Sprintf("Player %d", base), RedStarLevel: base + 1}
	}
	member, joined, against := info(5051), info(5061), info(5763)
	payout := 5226
	want := &Star{
		ID: 5001, Type: WhiteStar, Owner: 5002, Subtick: 5003, Counter: 5004,
		Anomaly:           &Anomaly{ID: 5005, Position: Point{5006, 5007}, Sector: &Hex{5008, 5009}},
		PlayersWithAccess: []PlayerID{5010},
		Players:           []PlayerInfo{info(5040)},
		Quantum: &QuantumStarData{
			Level: 5020, Alliance: 5021, TicksToReveal: 5022, TicksToConceal: 5023, DaysPerReveal: 5024,
			HoursRushed: 5025, Supernova: 5026, LastTotalHydrogen: 5027, LastCollectedHydrogen: 5028,
			ShipmentMultiplierFP: 5029, ShipmentsCollected: 5030, BasesDestroyed: 5031, ShowIcePlanet: true,
			Gates: []QuantumGate{{Object: 5050, Member: &member, Boosts: true}},
		},
		RedStarScannerLevel: 5032,
		Name:                "XYZ-5033",
		Log: []LogEntry{{
			Type: "PlayerJoined", Time: 5060, Player: &joined, PlayerID: 5063, Object: 5064, Data: 5065,
			Position: Point{5066, 5067}, Channel: 5068,
		}},
		Ships: []Ship{{
			ID: 5201, Owner: 5202, Type: "Transport", Level: 5203, Drone: true, WhiteStarOnly: true, Refittable: true,
			HydrogenPer5000: 5221, RushDiscount: 5222, DroneRoot: &Point{5227, 5228},
			DroneBay: &DroneBay{Slot: 5223, Hold: 5224, LaunchHydrogen: 5225, PayoutPercent: &payout},
			Position: Point{5204, 5205},
			HP:       5206, MaxHP: 5207, DockedAt: 5208, Travelling: true, PreparingToDepart: true,
			Route: []Waypoint{{Object: 5301, Position: Point{5302, 5303}}},
			Cargo: []Shipment{shipment(5401)},
			Modules: []Module{{
				Type: "MiningBoost", Slot: 5501, Level: 5502, CooldownTicks: 5503, ActiveTicks: 5504,
				Ready: true, NotReady: "not ready for a test", NotReadyID: "TID_TEST", SpeedsMining: true,
				Unlocked: true, LaunchesDrone: true, NeedsTarget: true,
			}},
			Miner: &Miner{
				Mining: true, MiningSector: &Hex{5601, 5602}, TargetField: 5603, HydrogenFP3: 5604,
				CapacityFP3: 5605, Program: []Hex{{5607, 5608}}, ProgramLength: 5606, WaitingForStorage: true,
			},
			Wears: []int{5609}, SlotTypes: []int{5610},
			HoldUsed: 5210, HoldSize: 5211, ShipmentDrone: &ShipmentDrone{Hydrogen: 5212, SecondsLeft: 5213},
		}},
		Objects: []Object{{
			ID: 5701, Owner: 5702, Class: "LogicSpaceBuilding", Type: "ResearchStation", Position: Point{5703, 5704},
			Shipments: []Shipment{shipment(5711)},
			Storage:   []StoredArtifact{{Position: 5721, Locked: true, Artifact: shipment(5722)}},
			Stores:    true, UnderConstruction: true,
			Lane: &Lane{LinkedTo: 5705, LastLinkedTo: 5706, ActivationTicksLeft: 5707, ActivationSeconds: 5710},
			Research: []ResearchSlot{{
				Slot: 5731, Artifact: &researched, TicksLeft: 5738, UnderResearch: true,
				ReadyToCollect: true,
			}},
			ResearchStation: true,
			Sector:          &Hex{5708, 5709},
			Level:           &level,
			Construction:    &Construction{SecondsLeft: 5741, SecondsInAll: 5742},
			Scanner:         &Scanner{Target: &Hex{5743, 5744}, TicksLeft: 5745, SecondsLeft: 5746, ScanSeconds: 5747},
			Moon: &Moon{
				Size: 5748, Planet: 5749, Center: Point{5750, 5751}, Radius: 5752, Angle: 5753, PeriodSeconds: 5754,
			},
			HydrogenLeft:     &hydrogen,
			HydrogenLeftFP3:  &hydrogenFP3,
			MakesShipments:   true,
			MaxShipments:     5756,
			HoldsShipments:   true,
			FreeRoom:         5771,
			Dock:             Point{X: 5772, Y: 5773},
			ShipmentTimer:    &ShipmentTimer{TicksToNext: 5774, PeriodSeconds: 5775, Generating: true},
			CanMakeShipments: true,
			StorageMax:       5757,
			Transfer:         &Transfer{HydrogenDeposit: 5758, Auto: true},
			ArtifactBoost:    &ArtifactBoost{Max: 5759, Boosted: 5760},
			CerberusBase:     &CerberusBase{HP: 5761, Shield: 5762, VulnerableTo: &against},
			Upgrading:        true,
		}},
		Sectors: []Sector{{
			Hex: Hex{5101, 5102}, Center: Point{5103, 5104}, Explored: true, Cerberus: true,
			ScannedBy: 5105, ScanSecondsLeft: 5106, Scannable: true, NextFieldTicks: 5109,
			Data: &SectorData{
				Index: 5107, Name: "SL4_1", PlanetTypes: []string{"gas_lv2"}, Bases: 5108, BlueStarAnomaly: true,
			},
			PlanetsAndMoons: []ObjectID{5111}, AsteroidFields: []ObjectID{5112}, Buildings: []ObjectID{5113},
		}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ReadStar:\n got %+v\nwant %+v", *got, *want)
	}
}

func TestThePlayerDesignsAndStateCopyEveryField(t *testing.T) {
	client := openFake(t)
	player, err := client.ReadPlayer()
	if err != nil || *player != (Player{
		ID: 5801, HomeStar: 5802, Credits: 5803, HydrogenFP3: 5804, Name: "Tester", Level: 5805, XP: 5806,
		LevelXP: 5807, NextLevelXP: 5808, CreditCap: 5809, Hydrogen: 5810, HydrogenCap: 5811, CreditsPerHour: 5812,
		HydrogenPerHour: 5813, NextIncomeSeconds: 5814, Crystals: 5815, Ships: 5816, ShipSlots: 5817,
	}) {
		t.Errorf("ReadPlayer = %+v, %v", player, err)
	}
	designs, err := client.ReadDesigns()
	wantDesigns := []Design{{
		Index: 5901, Name: " Mining ", ShipType: "Miner",
		Modules: []DesignModule{{Slot: 5902, Type: "HydroReplicator", QuantumType: 5903}},
	}}
	if err != nil || !reflect.DeepEqual(designs, wantDesigns) {
		t.Errorf("ReadDesigns = %+v, %v, want %+v", designs, err, wantDesigns)
	}
	next := int64(5952)
	wantInfo := []InfoRow{{
		Label: "TID_LABEL", Description: "TID_LABEL_DESCR", Unit: "TID_PER_DAY", Kind: InfoCountdown, Now: 5951, Next: &next, Of: 5953,
		Resource: InfoHydrogen, Boosted: true, UpgradeOnly: true,
	}}
	if info, err := client.ReadInfo(93); err != nil || !reflect.DeepEqual(info, wantInfo) || fakeLast().args[0] != 93 {
		t.Errorf("ReadInfo(93) = %+v, %v, want %+v for object 93", info, err, wantInfo)
	}
	if _, err := client.ReadInfo(-1); !errors.Is(err, ErrNotFound) {
		t.Errorf("ReadInfo of no object = %v, want ErrNotFound", err)
	}
	wantChat := []ChatLine{
		{
			ID: 6101, Type: "ChatLine", Sender: &PlayerInfo{ID: 6103, Name: "Player 1", RedStarLevel: 7}, Sent: time.UnixMilli(1767225600000).UTC(),
			Text: "hello", Channel: 2, IntParam: -1, LongParam: -1,
		},
		{
			ID: 6102, Type: "AllianceJoin", Sent: time.UnixMilli(1767225600001).UTC(), Channel: 2, IntParam: 6104, LongParam: -1,
			StringParam: "param",
		},
	}
	if chat, err := client.ReadChat(ChatCorporation); err != nil || !reflect.DeepEqual(chat, wantChat) || fakeLast().args[0] != 1 {
		t.Errorf("ReadChat(ChatCorporation) = %+v, %v, want %+v from page 1", chat, err, wantChat)
	}
	offered, err := client.Designs(91)
	if err != nil || !slices.Equal(offered, []int{6001, 6002}) || fakeLast().args[0] != 91 {
		t.Errorf("Designs(91) = %v, %v, want [6001 6002] for ship 91", offered, err)
	}
	cost, err := client.QuantumStarJumpCost(92, 12)
	if err != nil || cost != 6100 || !slices.Equal(fakeLast().args, []int64{92, 12}) {
		t.Errorf("QuantumStarJumpCost(92, 12) = %d, %v, want 6100 for ship 92 at level 12", cost, err)
	}
	if _, err := client.QuantumStarJumpCost(-1, 12); !errors.Is(err, ErrNotFound) {
		t.Errorf("QuantumStarJumpCost of no ship = %v, want ErrNotFound", err)
	}
	wantState := Connection{
		Connected: true, LoggedIn: true, StarsLoaded: 4001, InTransition: true, Star: 4002,
		QuantumStar: 4003, Lost: true, LostReason: 4004, LostFinal: true, Maintenance: true, ReloadRequested: true,
		LostText: "lost for a test",
	}
	if got := client.State(); got != wantState {
		t.Errorf("State = %+v, want %+v", got, wantState)
	}
}

func TestOpenPassesItsStateAndOptions(t *testing.T) {
	var lines []string
	var mu sync.Mutex
	logger := slog.New(slog.NewTextHandler(writerFunc(func(p []byte) {
		mu.Lock()
		lines = append(lines, string(p))
		mu.Unlock()
	}), nil))
	var seen []Message
	gate := func(m Message) bool { seen = append(seen, m); return m.Command != "Refused" }
	fakeAnswer(resultOK, "", "")
	client, err := Open("the state", ReportAndroid(), WithLogger(logger), WithSendGate(gate))
	if err != nil {
		t.Fatalf("Open = %v, want nil", err)
	}
	if got := fakeLast(); got.name != "open_client" || got.text != "the state" || !slices.Equal(got.args, []int64{1}) {
		t.Errorf("open_client got %+v, want the state and report_android 1", got)
	}
	if fakeGate(7, "LogicMessageAddCommand", "Refused", 93) != 0 || fakeGate(8, "Other", "", -1) != 1 {
		t.Error("the gate's answers did not reach the library")
	}
	wantSeen := []Message{
		{Type: 7, Name: "LogicMessageAddCommand", Command: "Refused", Target: 93},
		{Type: 8, Name: "Other", Command: "", Target: None},
	}
	if !reflect.DeepEqual(seen, wantSeen) {
		t.Errorf("the gate saw %+v, want %+v", seen, wantSeen)
	}
	fakeLog("a line of the client", true)
	client.Close()
	mu.Lock()
	defer mu.Unlock()
	if len(lines) != 1 || !strings.Contains(lines[0], "a line of the client") || !strings.Contains(lines[0], "client=true") {
		t.Errorf("logged %q, want the line with client=true", lines)
	}
	if fakeGate(1, "", "", 0) != -1 {
		t.Error("Close left the send gate set")
	}
}

func TestLinkDeviceAndCreateAccountPassTheirArguments(t *testing.T) {
	fakeAnswer(resultOK, "", "")
	if err := LinkDevice(context.Background(), "the state", "ABCD"); err != nil {
		t.Errorf("LinkDevice = %v, want nil", err)
	}
	if got := fakeLast(); got.name != "link_device" || got.text != "the state|ABCD" || fakeStopped() {
		t.Errorf("link_device got %+v, stopped %v, want the state and code, not stopped", got, fakeStopped())
	}
	if err := CreateAccount(context.Background(), "another state"); err != nil {
		t.Errorf("CreateAccount = %v, want nil", err)
	}
	if got := fakeLast(); got.name != "create_account" || got.text != "another state|" {
		t.Errorf("create_account got %+v, want the state", got)
	}
	fakeAnswer(resultRefused, "the code is not known", "")
	defer fakeAnswer(resultOK, "", "")
	if err := LinkDevice(context.Background(), "the state", "WXYZ"); err == nil ||
		err.Error() != "hslabs: the code is not known" {
		t.Errorf("LinkDevice refused = %v, want hslabs: the code is not known", err)
	}
}

func TestSignInWithSteamTicketPassesTheFolderAndTheTicket(t *testing.T) {
	fakeAnswer(resultOK, "", "")
	if err := SignInWithSteamTicket(context.Background(), "the state", []byte{0x14, 0x00, 0xab, 0xff}); err != nil {
		t.Errorf("SignInWithSteamTicket = %v, want nil", err)
	}
	if got := fakeLast(); got.name != "sign_in_with_steam_ticket" || got.text != "the state|1400abff" || fakeStopped() {
		t.Errorf("sign_in_with_steam_ticket got %+v, stopped %v, want the state and the ticket", got, fakeStopped())
	}
	fakeAnswer(resultRefused, "the server knows no account bound to this Steam account", "")
	defer fakeAnswer(resultOK, "", "")
	if err := SignInWithSteamTicket(context.Background(), "the state", []byte{1}); err == nil ||
		err.Error() != "hslabs: the server knows no account bound to this Steam account" {
		t.Errorf("SignInWithSteamTicket refused = %v", err)
	}
}

func TestStartupKeyFingerprintGivesTheFingerprintOrWhyNot(t *testing.T) {
	fakeAnswer(resultOK, "", "")
	if fingerprint, err := StartupKeyFingerprint(); err != nil || fingerprint != "0123456789ab" {
		t.Errorf("StartupKeyFingerprint = %q, %v, want the fake's", fingerprint, err)
	}
	fakeAnswer(resultRefused, "the runtime has not started", "")
	defer fakeAnswer(resultOK, "", "")
	if fingerprint, err := StartupKeyFingerprint(); err == nil || fingerprint != "" ||
		err.Error() != "hslabs: the runtime has not started" {
		t.Errorf("StartupKeyFingerprint refused = %q, %v", fingerprint, err)
	}
}

func TestHoldsStartupKeyTellsWhetherDataHoldsIt(t *testing.T) {
	fakeAnswer(resultOK, "", "")
	cases := []struct {
		data string
		want bool
	}{
		{"a line with FAKE-STARTUP-KEY in it", true},
		{"FAKE-STARTUP-KEY", true},
		{"FAKE-STARTUP-KE", false},
		{"", false},
	}
	for _, c := range cases {
		if got, err := HoldsStartupKey([]byte(c.data)); err != nil || got != c.want {
			t.Errorf("HoldsStartupKey(%q) = %v, %v, want %v", c.data, got, err, c.want)
		}
	}
	if got := fakeLast(); got.name != "holds_startup_key" {
		t.Errorf("the last call was %+v, want holds_startup_key", got)
	}
	fakeAnswer(resultRefused, "the runtime has not started", "")
	defer fakeAnswer(resultOK, "", "")
	if got, err := HoldsStartupKey([]byte("FAKE-STARTUP-KEY")); err == nil || got ||
		err.Error() != "hslabs: the runtime has not started" {
		t.Errorf("HoldsStartupKey refused = %v, %v", got, err)
	}
}

func TestExportAccountGivesTheLoginOrWhyNot(t *testing.T) {
	fakeAnswer(resultOK, "", "")
	login, err := ExportAccount("the state")
	if err != nil || login != "5629499534213120:3f2b8c1e-9d4a-4e6b-a1c7-58e0d2f4b9a3" {
		t.Errorf("ExportAccount = %q, %v, want the made-up login", login, err)
	}
	if got := fakeLast(); got.name != "export_account" || got.text != "the state" {
		t.Errorf("export_account got %+v, want the state", got)
	}
	fakeAnswer(resultRefused, "the folder holds no account the client can read", "")
	defer fakeAnswer(resultOK, "", "")
	if login, err := ExportAccount("empty"); err == nil || login != "" ||
		err.Error() != "hslabs: the folder holds no account the client can read" {
		t.Errorf("ExportAccount of an empty folder = %q, %v", login, err)
	}
}

type writerFunc func(p []byte)

func (f writerFunc) Write(p []byte) (int, error) { f(p); return len(p), nil }

func TestReadTablesCopiesEveryField(t *testing.T) {
	client := openFake(t)
	got, err := client.ReadTables()
	if err != nil {
		t.Fatalf("ReadTables = %v, want nil", err)
	}
	model := "base_model"
	want := &Tables{
		YellowStarSectors: []SectorRow{{
			Index: 6001, Name: "SL4_1", Weight: 6002, MinScannerLevel: 6003, BlueStarAnomaly: true,
			PlanetTypes: []string{"gas_lv2"}, Moons: 6004, AsteroidsMax: 6005, HydrogenPerDay: 6006, Bases: 6007,
			BaseModel: &model,
		}},
		PlanetTypes: []PlanetType{{
			Name: "gas_lv2", ColonizeCost: 6011, Models: []string{"Gas_Model"}, CreditStorage: []int{6012, 6013},
		}},
		BuildingTypes: []BuildingType{{
			Name: "Scanner", Levels: 6021, SeparatePerLevel: true,
			ByLevel: []BuildingLevel{{Cost: 6022, BuildSeconds: 6023, RedStarLevel: 6024, ScanCost: 6025, ScanSeconds: -1}},
		}},
		PlanetUpgrades: []PlanetUpgrade{{Cost: 6031, Seconds: 6032, RedStarLevel: 6033}},
		RedStarScanner: "RedStarScanner",
		HydrogenUnit:   1000,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ReadTables:\n got %+v\nwant %+v", *got, *want)
	}
}

func TestQuoteBuildingGivesTheGamesQuoteAndRefusesAnUnknownType(t *testing.T) {
	client := openFake(t)
	got, err := client.QuoteBuilding("Scanner")
	if err != nil || *got != (BuildingQuote{Similar: 6041, Cost: 6042, Seconds: 6043}) {
		t.Errorf("QuoteBuilding(Scanner) = %+v, %v", got, err)
	}
	var refused *RefusedError
	if _, err := client.QuoteBuilding("Nothing"); !errors.As(err, &refused) {
		t.Errorf("QuoteBuilding(Nothing) = %v, want a *RefusedError", err)
	}
}

func TestTheMessageListenerGetsEachMessageAndStopsWhenCleared(t *testing.T) {
	var seen []ConnectionMessage
	SetMessageListener(func(m ConnectionMessage) { seen = append(seen, m) })
	fakeListen(true, 12, "LogicMessageSolarSystemData", []byte{12, 0, 7}, 40, false)
	fakeListen(false, 3, "LogicMessageRequestLogin", nil, 64, true)
	SetMessageListener(nil)
	if fakeListen(true, 1, "", nil, 0, false) != -1 {
		t.Error("the listener is still set after SetMessageListener(nil)")
	}
	want := []ConnectionMessage{
		{FromServer: true, Type: 12, Name: "LogicMessageSolarSystemData", Bytes: []byte{12, 0, 7}, WireBytes: 40},
		{Type: 3, Name: "LogicMessageRequestLogin", WireBytes: 64, Withheld: true},
	}
	if !reflect.DeepEqual(seen, want) {
		t.Errorf("tapped %+v, want %+v", seen, want)
	}
}

func TestARebuiltStarCopiesWhatTheLibraryGivesIt(t *testing.T) {
	read, err := ReadRecordedMessage([]byte{byte(RecordedClientTurn), 9, 14, 33})
	if err != nil {
		t.Fatal(err)
	}
	if read.Kind != RecordedClientTurn || read.Star != 9 || read.Subtick != 14 || read.Checksum != 33 ||
		read.Name != "LogicMessageFake" || read.FastForwardSeconds != 7 {
		t.Errorf("ReadRecordedMessage = %+v", read)
	}
	if _, err := LoadRebuiltStar([]byte{byte(RecordedOther), 9}); !errors.As(err, new(*RefusedError)) {
		t.Errorf("loading a message that is no snapshot gave %v, want a refusal", err)
	}
	star, err := LoadRebuiltStar([]byte{byte(RecordedStarData), 9})
	if err != nil {
		t.Fatal(err)
	}
	defer star.Close()
	if star.ID() != 9 || star.Subtick() != 10 || star.Checksum() != 1000 || TicksPerSecond() != 10 {
		t.Errorf("star %d at %d, checksum %d", star.ID(), star.Subtick(), star.Checksum())
	}
	orders, last, err := star.Schedule([]byte{byte(RecordedScheduledOrders), 9, 8, 11, 12})
	if err != nil || orders != 2 || last != 12 {
		t.Errorf("Schedule = %d, %d, %v; want 2, 12", orders, last, err)
	}
	if _, _, err := star.Schedule([]byte{byte(RecordedHeldOrders), 9}); err == nil {
		t.Error("scheduling a held orders message as scheduled orders was taken")
	}
	ship := ObjectID(3)
	if due := star.Due(); !reflect.DeepEqual(due, []RebuiltOrder{{
		Subtick: 11, Class: "LogicCommandActivateModule", Player: 77, Ship: &ship, Module: "Laser", Runs: true,
	}}) {
		t.Errorf("Due = %+v", due)
	}
	if err := star.Tick(); err != nil || star.Subtick() != 11 {
		t.Errorf("Tick: %v, at %d", err, star.Subtick())
	}
	if due := star.Due(); len(due) != 1 || due[0].Runs || due[0].Ship != nil {
		t.Errorf("the order at 12 = %+v, want one the star does not take, naming no ship", due)
	}
	held, heldLast, err := star.ScheduleHeld([]byte{byte(RecordedHeldOrders), 9})
	if err != nil || held != 3 || heldLast != 61 {
		t.Errorf("ScheduleHeld = %d, %d, %v", held, heldLast, err)
	}
	want := []RebuiltShip{{
		ID: 3, Owner: 77, Type: "Battleship", Level: 6, HP: 900, MaxHP: 1000, LastDamagedBy: 78, Jumping: true,
		DroneLifetimeTicks: 4,
	}}
	if ships := star.Ships(); !reflect.DeepEqual(ships, want) {
		t.Errorf("Ships = %+v", ships)
	}
	if star.PlayerName(77) != "player 77" {
		t.Errorf("PlayerName = %q", star.PlayerName(77))
	}
	if view, err := star.Read(); err != nil || view.ID != 5001 {
		t.Errorf("Read = %+v, %v", view, err)
	}
}

func TestReplayPassesTheMessagesBytes(t *testing.T) {
	fakeAnswer(resultOK, "", "")
	client, err := Open("the state")
	if err != nil {
		t.Fatalf("Open = %v, want nil", err)
	}
	defer client.Close()
	if err := client.Replay([]byte{0x4e, 0x20, 7}); err != nil {
		t.Fatalf("Replay = %v, want nil", err)
	}
	if got := fakeLast(); got.name != "replay_message" || !slices.Equal(got.args, []int64{3, 0x4e, 0x20, 7}) {
		t.Errorf("replay_message got %+v, want the size and the bytes", got)
	}
	if err := client.Replay(nil); err != nil {
		t.Fatalf("Replay(nil) = %v, want nil", err)
	}
	if got := fakeLast(); !slices.Equal(got.args, []int64{0}) {
		t.Errorf("replay_message got %+v, want no bytes", got)
	}
}

func TestARebuiltStarGivesCorporationsDeparturesAndRecordedHeldOrders(t *testing.T) {
	star, err := LoadRebuiltStar([]byte{byte(RecordedStarData), 9})
	if err != nil {
		t.Fatal(err)
	}
	defer star.Close()
	if corporation, err := star.PlayerCorporation(77); err != nil || corporation != 177 {
		t.Errorf("PlayerCorporation(77) = %d, %v; want 177", corporation, err)
	}
	if _, err := star.PlayerCorporation(0); !errors.Is(err, ErrNotFound) {
		t.Errorf("PlayerCorporation(0) gave %v, want ErrNotFound", err)
	}
	if left, err := star.TakeDepartures(); err != nil || len(left) != 0 {
		t.Errorf("TakeDepartures() before recording = %+v, %v", left, err)
	}
	star.RecordDepartures(true)
	want := []Departure{{Ship: 9601, Owner: 9602, Type: "Battleship", Level: 5, How: LeftJumpedAway}}
	if left, err := star.TakeDepartures(); err != nil || !reflect.DeepEqual(left, want) {
		t.Errorf("TakeDepartures() = %+v, %v; want %+v", left, err, want)
	}
	star.RecordDepartures(false)
	held, err := ReadHeldOrders([]byte{byte(RecordedHeldOrders), 9})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(held, []HeldOrder{{
		Subtick: 9701, Player: 9702, Command: "SetStaticObjectWaypoint", Target: 9703,
	}}) {
		t.Errorf("ReadHeldOrders = %+v", held)
	}
	for _, bytes := range [][]byte{nil, {byte(RecordedOther), 9}} {
		if _, err := ReadHeldOrders(bytes); !errors.As(err, new(*RefusedError)) {
			t.Errorf("ReadHeldOrders(%v) gave %v, want a refusal", bytes, err)
		}
	}
}

func TestARecordedExportGivesAStarsSaveDataAndEachDescription(t *testing.T) {
	star, err := ExportRecordedMessage([]byte{byte(RecordedStarData), 9})
	if err != nil {
		t.Fatal(err)
	}
	if !star.Star || !reflect.DeepEqual(star.SaveData, []byte{7, 8, 9}) || string(star.JSON) != "{\n  \"star\": 1\n}" {
		t.Errorf("the star's export = %+v", star)
	}
	player, err := ExportRecordedMessage([]byte{byte(RecordedPlayerUpdate), 9})
	if err != nil {
		t.Fatal(err)
	}
	if player.Star || player.SaveData != nil || string(player.JSON) != "{\n  \"player\": 1\n}" {
		t.Errorf("the player's export = %+v", player)
	}
	for _, other := range [][]byte{nil, {byte(RecordedScheduledOrders), 9}} {
		if _, err := ExportRecordedMessage(other); !errors.Is(err, ErrNotFound) {
			t.Errorf("exporting %v gave %v, want ErrNotFound", other, err)
		}
	}
	if _, err := ExportRecordedMessage([]byte{byte(RecordedOther), 1}); err == nil || errors.Is(err, ErrNotFound) {
		t.Errorf("an unreadable message gave %v, want a failure", err)
	}
}

func TestARebuiltStarGivesTheFastForwardItsLoadRecordedAndTheReplayItKept(t *testing.T) {
	plain, err := LoadRebuiltStar([]byte{byte(RecordedStarData), 7})
	if err != nil {
		t.Fatal(err)
	}
	defer plain.Close()
	if _, err := plain.FastForwardOnLoad(); !errors.Is(err, ErrNotFound) {
		t.Errorf("a star loaded plainly gave a fast-forward: %v", err)
	}
	if _, err := plain.EndReplay(); !errors.Is(err, ErrNotFound) {
		t.Errorf("a star with no replay begun ended one: %v", err)
	}
	star, err := LoadRebuiltStarRecordingFastForward([]byte{byte(RecordedStarData), 7})
	if err != nil {
		t.Fatal(err)
	}
	defer star.Close()
	ff, err := star.FastForwardOnLoad()
	if err != nil {
		t.Fatal(err)
	}
	if ff.Star != 9501 || !ff.Arrived.IsZero() || ff.Seconds != 3600 || ff.Steps != 9502 || len(ff.States) != 2 {
		t.Errorf("the fast-forward = %+v, want star 9501, no arrival, 3600 s, 9502 steps, 2 states", ff)
	}
	corporation := int64(44)
	star.RecordReplay(33, &corporation)
	if got := fakeLast(); got.name != "rebuilt_star_record_replay" || !slices.Equal(got.args, []int64{33, 1, 44}) {
		t.Errorf("RecordReplay called %+v", got)
	}
	star.SampleReplay()
	star.SampleReplay()
	star.NoteReplayOrder("LogicCommandActivateModule", 33, 5, "Barrier", true)
	if got := fakeLast(); got.text != "LogicCommandActivateModule Barrier" || !slices.Equal(got.args, []int64{33, 5, 1}) {
		t.Errorf("NoteReplayOrder called %+v", got)
	}
	star.NoteReplayLoss(6, 0, "jumped")
	if got := fakeLast(); got.text != "jumped" || !slices.Equal(got.args, []int64{6, 0}) {
		t.Errorf("NoteReplayLoss called %+v", got)
	}
	replay, err := star.EndReplay()
	if err != nil {
		t.Fatal(err)
	}
	if replay.Star != 7 || replay.Clock != 2200*time.Millisecond || string(replay.JSON) != `{"frames":[]}` {
		t.Errorf("the replay = %+v, want star 7, 2 frames and 2 notes", replay)
	}
	star.RecordReplay(33, nil)
	if got := fakeLast(); !slices.Equal(got.args, []int64{33, 0, 0}) {
		t.Errorf("RecordReplay with no corporation called %+v", got)
	}
}
