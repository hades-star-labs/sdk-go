//go:build hslabsfake

package hslabs

import (
	"maps"
	"reflect"
	"slices"
	"testing"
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
