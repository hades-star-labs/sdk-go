// print_star logs in, waits for the player's star, and prints the player's ships, credits and hydrogen. The runtime
// starts from the game's folder, which HSLABS_GAME names.
//
//	HSLABS_GAME=<game folder> print_star <state folder>
package main

import (
	"fmt"
	"os"
	"time"

	"github.com/hades-star-labs/sdk-go/hslabs"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: HSLABS_GAME=<game folder> print_star <state folder>")
		os.Exit(2)
	}
	client, err := hslabs.Open(os.Args[1])
	if err != nil {
		fail(err.Error())
	}
	defer client.Close()
	if err := client.Connect(); err != nil {
		fail("not connecting: " + err.Error())
	}
	// The login and the first star go on in the steps: one a frame, about two minutes at most.
	deadline := time.Now().Add(2 * time.Minute)
	for !client.State().InAStar() {
		if state := client.State(); state.Lost {
			fail("connection lost: " + state.LostText)
		}
		if time.Now().After(deadline) {
			fail("no star after two minutes")
		}
		client.Step()
		time.Sleep(16 * time.Millisecond)
	}
	star, err := client.ReadStar()
	if err != nil {
		fail(err.Error())
	}
	player, err := client.ReadPlayer()
	if err != nil {
		fail(err.Error())
	}
	fmt.Printf("star %d at tick %d: %d ships, %d objects; credits %d, hydrogen %.1f\n", star.ID, star.Subtick,
		len(star.Ships), len(star.Objects), player.Credits, float64(player.HydrogenFP3)/1000)
	for _, ship := range star.Ships {
		if ship.Owner == player.ID {
			fmt.Printf("  %s %d, hull %d/%d, %d modules\n", ship.Type, ship.ID, ship.HP, ship.MaxHP, len(ship.Modules))
		}
	}
}

func fail(why string) {
	fmt.Fprintln(os.Stderr, why)
	os.Exit(1)
}
