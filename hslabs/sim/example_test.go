package sim_test

import (
	"fmt"
	"log"

	"github.com/hades-star-labs/sdk-go/hslabs"
	"github.com/hades-star-labs/sdk-go/hslabs/sim"
)

// A forecast plays a copy of the star on, sending nothing: here, what a scan would reveal once the star's counter has
// rolled on.
func ExampleForecast() {
	var client *hslabs.Client // logged in and in a star, as in package hslabs's example
	scanner, sector := hslabs.ObjectID(40), hslabs.Hex{Q: 2, R: -1}

	ahead, err := sim.Forecast(client)
	if err != nil {
		log.Fatal(err)
	}
	defer ahead.Close() // before the client
	if _, err := ahead.Plan(hslabs.ScanSectorWith{Scanner: scanner, Sector: sector}); err != nil {
		log.Print(err) // the game would not start that scan now
		return
	}
	if err := sim.RollCounter(ahead, 12); err != nil {
		log.Print(err)
		return
	}
	if err := sim.RevealSector(ahead, scanner, sector.Q, sector.R); err != nil {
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
