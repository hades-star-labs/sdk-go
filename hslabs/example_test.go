package hslabs_test

import (
	"errors"
	"fmt"
	"log"
	"os"
	"sync"
	"time"

	"github.com/hades-star-labs/sdk-go/hslabs"
)

// The runtime starts from the game's folder, which HSLABS_GAME names. The client logs in, waits for its star, and
// moves a ship only when the game would take the order.
func Example() {
	client, err := hslabs.Open("state")
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()
	if err := client.Connect(); err != nil {
		log.Print(err)
		return
	}
	for !client.State().InAStar() {
		client.Step()
		time.Sleep(16 * time.Millisecond)
	}

	move := hslabs.MoveShip{Ship: 12, To: 3}
	plan, err := client.Plan(move)
	var refused *hslabs.RefusedError
	switch {
	case errors.As(err, &refused):
		fmt.Println("the game would not:", refused.Reason)
	case err != nil:
		log.Print(err)
		return
	default:
		fmt.Printf("it costs %.1f hydrogen\n", float64(plan.HydrogenFP3)/1000)
		if _, err := client.Send(move); err != nil {
			log.Print(err)
			return
		}
	}
}

// A forecast plays a copy of the star on, sending nothing: here, what a scan would reveal once the star's counter has
// rolled on.
func ExampleClient_Forecast() {
	var client *hslabs.Client // logged in and in a star, as in the package example
	scanner, sector := hslabs.ObjectID(40), hslabs.Hex{Q: 2, R: -1}

	ahead, err := client.Forecast()
	if err != nil {
		log.Fatal(err)
	}
	defer ahead.Close() // before the client
	if _, err := ahead.Plan(hslabs.ScanSectorWith{Scanner: scanner, Sector: sector}); err != nil {
		log.Print(err) // the game would not start that scan now
		return
	}
	if err := ahead.RollCounter(12); err != nil {
		log.Print(err)
		return
	}
	if err := ahead.RevealSector(scanner, sector.Q, sector.R); err != nil {
		log.Print(err)
		return
	}
	star, err := ahead.ReadStar()
	if err != nil {
		log.Print(err)
		return
	}
	for _, s := range star.Sectors {
		if s.Hex == sector && s.Data != nil {
			fmt.Println("revealed", s.Data.Name, s.Data.PlanetTypes)
		}
	}
}

// Asking the server is an order too: the answer arrives in a later step.
func ExampleAskForMembers() {
	var client *hslabs.Client // logged in and in a star
	var corporation int64     // the player's corporation, such as Client.PlayerCorporation gives

	if _, err := client.Send(hslabs.AskForMembers{Corporation: corporation}); err != nil {
		log.Fatal(err)
	}
	for {
		client.Step()
		levels, answers, err := client.MemberLevels()
		if err != nil {
			log.Fatal(err)
		}
		if answers > 0 {
			fmt.Println(len(levels), "members' Red Star levels")
			return
		}
		time.Sleep(16 * time.Millisecond)
	}
}

// Fights are recorded as the client ticks its star; the events and tallies are taken between steps.
func ExampleClient_RecordFights() {
	var client *hslabs.Client // logged in and in a star

	client.RecordFights(true)
	for range 60 * 60 { // a minute of steps
		client.Step()
		time.Sleep(16 * time.Millisecond)
	}
	events, err := client.TakeFightEvents()
	if err != nil {
		log.Fatal(err)
	}
	for _, e := range events {
		fmt.Println(e.Kind, e.Ship, "of", e.Owner, "by", e.By)
	}
	tallies, err := client.TakeFightTallies()
	if err != nil {
		log.Fatal(err)
	}
	for _, t := range tallies {
		fmt.Println(t.Player, "dealt", t.ToCerberus, "and took", t.Received)
	}
}

// The message listener keeps what the client sends and receives, for a program to rebuild the star from later. It
// runs on the connection's threads, so it must not call the client.
func ExampleSetMessageListener() {
	var mu sync.Mutex
	var kept [][]byte
	hslabs.SetMessageListener(func(m hslabs.ConnectionMessage) {
		if m.Withheld {
			return
		}
		mu.Lock()
		defer mu.Unlock()
		kept = append(kept, m.Bytes)
	})
	// ... connect and step ...
	hslabs.SetMessageListener(nil)
	mu.Lock()
	defer mu.Unlock()
	fmt.Println(len(kept), "messages")
}

// A rebuilt star plays a kept star again offline, from its snapshot and the orders the server confirmed, and gives
// the client's checksum at each tick to compare with the recording's.
func ExampleLoadRebuiltStar() {
	// The star is set up on the game's data tables: a client that never connects loads them.
	tables, err := hslabs.Open("state")
	if err != nil {
		log.Fatal(err)
	}
	defer tables.Close()

	snapshot, err := os.ReadFile("recording/00011-in-LogicMessageSolarSystemData.bin")
	if err != nil {
		log.Print(err)
		return
	}
	star, err := hslabs.LoadRebuiltStar(snapshot)
	if err != nil {
		log.Print(err)
		return
	}
	defer star.Close()
	// star.Schedule(...) for each ScheduledOrders message the recording kept for the star.
	for range 60 * hslabs.TicksPerSecond() { // a minute of the star
		for _, order := range star.Due() {
			if !order.Runs {
				fmt.Println("the star skips", order.Class)
			}
		}
		if err := star.Tick(); err != nil {
			log.Print(err)
			return
		}
	}
	fmt.Println("tick", star.Subtick(), "checksum", star.Checksum())
}

// A kept star or player message exports as the game's capture tool exports it beside a recording.
func ExampleExportRecordedMessage() {
	tables, err := hslabs.Open("state") // never connects: the data tables
	if err != nil {
		log.Fatal(err)
	}
	defer tables.Close()

	b, err := os.ReadFile("recording/00011-in-LogicMessageSolarSystemData.bin")
	if err != nil {
		log.Print(err)
		return
	}
	exported, err := hslabs.ExportRecordedMessage(b)
	if err != nil {
		log.Print(err) // ErrNotFound for a message that is neither
		return
	}
	if err := os.WriteFile("system.json", exported.JSON, 0o600); err != nil {
		log.Print(err)
		return
	}
}

// A replay of the client's star records as it ticks, in the capture tool's replay format.
func ExampleClient_RecordReplay() {
	var client *hslabs.Client // logged in and in a star

	client.RecordReplay(true, 10*time.Minute) // keep the last ten minutes
	for range 60 * 60 {
		client.Step()
		time.Sleep(16 * time.Millisecond)
	}
	replay, err := client.ReadReplay()
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile("replay.json", replay.JSON, 0o600); err != nil {
		log.Fatal(err)
	}
}
