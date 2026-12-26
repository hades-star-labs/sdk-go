// forecast_scan logs in and forecasts what a scan would reveal: on a copy of the star, it rolls the counter on as the
// star would before the scan ends, finishes the scan there and prints the sector it reveals. Nothing is sent: a
// forecast's orders and rolls stay in the copy. The runtime starts from the game's folder, which HSLABS_GAME names.
//
//	HSLABS_GAME=<game folder> forecast_scan <state folder> <scanner> <q> <r> [rolls]
package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/hades-star-labs/sdk-go/hslabs"
	"github.com/hades-star-labs/sdk-go/hslabs/sim"
)

func main() {
	if len(os.Args) != 5 && len(os.Args) != 6 {
		fmt.Fprintln(os.Stderr, "usage: HSLABS_GAME=<game folder> forecast_scan <state folder> <scanner> <q> <r> [rolls]")
		os.Exit(2)
	}
	numbers := make([]int, 4)
	for i, arg := range append(os.Args[2:], "0")[:4] {
		n, err := strconv.Atoi(arg)
		if err != nil {
			fail(err)
		}
		numbers[i] = n
	}
	scanner, sector, rolls := hslabs.ObjectID(numbers[0]), hslabs.Hex{Q: numbers[1], R: numbers[2]}, numbers[3]
	if err := forecast(os.Args[1], scanner, sector, rolls); err != nil {
		fail(err)
	}
}

func forecast(state string, scanner hslabs.ObjectID, sector hslabs.Hex, rolls int) error {
	client, err := logIn(state)
	if err != nil {
		return err
	}
	defer client.Close()
	counter, err := client.Counter()
	if err != nil {
		return err
	}

	ahead, err := sim.Forecast(client) // the star now, as a copy
	if err != nil {
		return err
	}
	defer ahead.Close() // a forecast goes before its client
	// Whether the scan is one the game would start now, on the copy.
	if _, err := ahead.Plan(hslabs.ScanSectorWith{Scanner: scanner, Sector: sector}); err != nil {
		return fmt.Errorf("the game would not scan it: %w", err)
	}
	if err := sim.RollCounter(ahead, rolls); err != nil {
		return err
	}
	if err := sim.RevealSector(ahead, scanner, sector.Q, sector.R); err != nil {
		return fmt.Errorf("not revealed: %w", err)
	}
	star, err := ahead.ReadStar()
	if err != nil {
		return err
	}
	for _, s := range star.Sectors {
		if s.Hex != sector || s.Data == nil {
			continue
		}
		anomaly := ""
		if s.Data.BlueStarAnomaly {
			anomaly = ", the Blue Star anomaly"
		}
		fmt.Printf("counter %d + %d rolls: %s, %s, %d Cerberus bases%s\n", counter, rolls, s.Data.Name,
			strings.Join(s.Data.PlanetTypes, " "), s.Data.Bases, anomaly)
	}
	return nil
}

// logIn opens a client on the state folder and steps it until it is in a star: one step a frame, about two minutes
// at most.
func logIn(state string) (*hslabs.Client, error) {
	client, err := hslabs.Open(state)
	if err != nil {
		return nil, err
	}
	if err := client.Connect(); err != nil {
		client.Close()
		return nil, fmt.Errorf("not connecting: %w", err)
	}
	deadline := time.Now().Add(2 * time.Minute)
	for !client.State().InAStar() {
		if state := client.State(); state.Lost {
			client.Close()
			return nil, errors.New("connection lost: " + state.LostText)
		}
		if time.Now().After(deadline) {
			client.Close()
			return nil, errors.New("no star after two minutes")
		}
		client.Step()
		time.Sleep(16 * time.Millisecond)
	}
	return client, nil
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
