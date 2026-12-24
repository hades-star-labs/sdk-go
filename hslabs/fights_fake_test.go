//go:build hslabsfake

package hslabs

import (
	"errors"
	"maps"
	"reflect"
	"slices"
	"testing"
	"time"
)

func TestAskingForTheStarStatusFillsTheConnectionsStatus(t *testing.T) {
	client := openFake(t)
	if _, err := client.Send(AskForStarStatus{}); err != nil || fakeLast().name != "ask_star_status" {
		t.Fatalf("Send(AskForStarStatus) = %v, last call %q", err, fakeLast().name)
	}
	if got := client.State(); !got.StatusReceived {
		t.Errorf("State().StatusReceived = false after the status came")
	}
	if got := client.WhiteStars(); !slices.Equal(got, []StarID{4005, 4006}) {
		t.Errorf("WhiteStars() = %v, want [4005 4006]", got)
	}
	if _, err := client.Plan(AskForStarStatus{}); err != nil || fakeLast().send {
		t.Errorf("Plan(AskForStarStatus) = %v, send %v", err, fakeLast().send)
	}
	if got := client.WhiteStars(); got != nil {
		t.Errorf("WhiteStars() with no status = %v, want nil", got)
	}
}

func TestStoppingAVisitMarksItRefused(t *testing.T) {
	client := openFake(t)
	if err := client.StopVisit(); err != nil || fakeLast().name != "stop_visit" {
		t.Fatalf("StopVisit() = %v, last call %q", err, fakeLast().name)
	}
	if !client.State().VisitRefused {
		t.Errorf("State().VisitRefused = false after a stopped visit")
	}
}

func TestHeldOrdersAndMemberLevelsCopyEachField(t *testing.T) {
	client := openFake(t)
	held, answers, err := client.HeldOrders()
	want := []HeldOrder{
		{Subtick: 5001, Player: 5003, Command: "SetStaticObjectWaypoint", Target: 5005},
		{Subtick: 5002, Player: 5004, Command: "ActivateModule", Target: None},
	}
	if err != nil || answers != 3 || !reflect.DeepEqual(held, want) {
		t.Errorf("HeldOrders() = %+v, %d, %v; want %+v, 3", held, answers, err, want)
	}
	levels, answers, err := client.MemberLevels()
	if err != nil || answers != 1 || !maps.Equal(levels, map[PlayerID]int{6001: 10, 6002: 11}) {
		t.Errorf("MemberLevels() = %v, %d, %v; want map[6001:10 6002:11], 1", levels, answers, err)
	}
}

func TestFightEventsAreTakenInBatchesUntilNoneAreLeft(t *testing.T) {
	client := openFake(t)
	client.RecordFights(true)
	if got := fakeLast(); got.name != "record_fights" || !slices.Equal(got.args, []int64{1}) {
		t.Errorf("RecordFights(true) called %+v", got)
	}
	events, err := client.TakeFightEvents()
	if err != nil || len(events) != 70 {
		t.Fatalf("TakeFightEvents() = %d events, %v; want 70", len(events), err)
	}
	want := FightEvent{Kind: FightLoss, Ship: "Battleship", Level: 7001, Owner: 7002, By: 7003, Cost: 7004}
	if events[1] != want {
		t.Errorf("event 1 = %+v, want %+v", events[1], want)
	}
	if more, err := client.TakeFightEvents(); err != nil || len(more) != 0 {
		t.Errorf("TakeFightEvents() again = %v, %v; want none", more, err)
	}
	tallies, err := client.TakeFightTallies()
	wantTally := FightTally{
		Player: 8001, ToCerberus: 8002, ToBases: 8003, Received: 8004, HydrogenMined: 8005, HydrogenUploaded: 8006,
		HydrogenDelivered: 8007,
	}
	if err != nil || !slices.Equal(tallies, []FightTally{wantTally}) {
		t.Errorf("TakeFightTallies() = %+v, %v; want [%+v]", tallies, err, wantTally)
	}
	client.RecordFights(false)
}

func TestAFightEventKindReadsAsAWord(t *testing.T) {
	for kind, word := range map[FightEventKind]string{FightKill: "kill", FightLoss: "loss", FightJump: "jump", FightRefresh: "refresh", 9: "unknown"} {
		if got := kind.String(); got != word {
			t.Errorf("%d.String() = %q, want %q", int(kind), got, word)
		}
	}
}

func TestDeparturesShipStatesAndCorporationsCopyEachField(t *testing.T) {
	client := openFake(t)
	client.RecordFights(true)
	defer client.RecordFights(false)
	left, err := client.TakeDepartures()
	if err != nil || len(left) != 3 {
		t.Fatalf("TakeDepartures() = %d, %v; want 3", len(left), err)
	}
	want := Departure{Ship: 9003, Owner: 9101, Type: "ChainRayDrone", Level: 9102, Drone: true, LastDamager: 9103, How: LeftExpired}
	if left[0] != want || left[1].How != LeftJumpedAway {
		t.Errorf("departures %+v, want first %+v and then jumped away", left, want)
	}
	if again, err := client.TakeDepartures(); err != nil || len(again) != 0 {
		t.Errorf("TakeDepartures() again = %v, %v; want none", again, err)
	}
	ships, err := client.ReadShipStates()
	wantShip := RebuiltShip{
		ID: 9201, Owner: 9202, Type: "Battleship", Level: 9203, HP: 9204, MaxHP: 9205, LastDamagedBy: 9206,
		Jumping: true, DestroyedPendingJump: true, Drone: true, DroneLifetimeTicks: 9207,
	}
	if err != nil || !slices.Equal(ships, []RebuiltShip{wantShip}) {
		t.Errorf("ReadShipStates() = %+v, %v; want [%+v]", ships, err, wantShip)
	}
	if got, err := client.PlayerCorporation(42); err != nil || got != 9301 || fakeLast().args[0] != 42 {
		t.Errorf("PlayerCorporation(42) = %d, %v", got, err)
	}
	if _, err := client.PlayerCorporation(0); !errors.Is(err, ErrNotFound) {
		t.Errorf("PlayerCorporation(0) = %v, want ErrNotFound", err)
	}
}

func TestADepartureKindReadsAsAWord(t *testing.T) {
	words := map[DepartureKind]string{
		LeftDestroyed: "destroyed", LeftExpired: "expired", LeftJumpedAway: "jumped", LeftDisbanded: "disbanded",
		LeftRemoved: "removed", 9: "unknown",
	}
	for kind, word := range words {
		if got := kind.String(); got != word {
			t.Errorf("%d.String() = %q, want %q", int(kind), got, word)
		}
	}
}

func TestARecordedReplayGivesItsStarClockAndJSON(t *testing.T) {
	client := openFake(t)
	if _, err := client.ReadReplay(); !errors.Is(err, ErrNotFound) {
		t.Errorf("ReadReplay() before recording = %v, want ErrNotFound", err)
	}
	client.RecordReplay(true, time.Minute)
	if got := fakeLast(); got.name != "record_replay" || !slices.Equal(got.args, []int64{1, 60}) {
		t.Errorf("RecordReplay(true, 1m) called %+v", got)
	}
	replay, err := client.ReadReplay()
	if err != nil {
		t.Fatal(err)
	}
	if replay.Star != 8001 || replay.Clock != 72500*time.Millisecond || string(replay.JSON) != `{"frames":[]}` {
		t.Errorf("ReadReplay() = %+v", replay)
	}
	client.RecordReplay(false, 0)
	if _, err := client.ReadReplay(); !errors.Is(err, ErrNotFound) {
		t.Errorf("ReadReplay() after recording = %v, want ErrNotFound", err)
	}
}

func TestATakenFastForwardGivesItsStarTimesAndStates(t *testing.T) {
	client := openFake(t)
	if _, err := client.TakeFastForward(); !errors.Is(err, ErrNotFound) {
		t.Errorf("TakeFastForward() before recording = %v, want ErrNotFound", err)
	}
	client.RecordFastForwards(true)
	defer client.RecordFastForwards(false)
	if got := fakeLast(); got.name != "record_fast_forwards" || !slices.Equal(got.args, []int64{1}) {
		t.Errorf("RecordFastForwards(true) called %+v", got)
	}
	taken, err := client.TakeFastForward()
	if err != nil {
		t.Fatal(err)
	}
	if taken.Star != 9501 || !taken.Arrived.Equal(time.UnixMilli(1797760000123)) || taken.Seconds != 3600 ||
		taken.Steps != 9502 || len(taken.States) != 2 {
		t.Fatalf("TakeFastForward() = %+v", taken)
	}
	if taken.States[1].SecondsIn != 3600 || taken.States[1].Star == nil || taken.States[1].Star.ID != 5001 {
		t.Errorf("the last state = %+v", taken.States[1])
	}
	if _, err := client.TakeFastForward(); !errors.Is(err, ErrNotFound) {
		t.Errorf("TakeFastForward() again = %v, want ErrNotFound", err)
	}
}

func TestAReplayReadNowGivesOneFrameOfTheStarWithNoRecording(t *testing.T) {
	client := openFake(t)
	replay, err := client.ReadReplayNow()
	if err != nil {
		t.Fatal(err)
	}
	if replay.Star != 8002 || replay.Clock != 0 || string(replay.JSON) != `{"frames":[]}` {
		t.Errorf("ReadReplayNow() = %d, %v, %s", replay.Star, replay.Clock, replay.JSON)
	}
}
