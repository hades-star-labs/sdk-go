package hslabs_test

import (
	"errors"
	"fmt"
	"log"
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
		log.Fatal(err)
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
		log.Fatal(err)
	default:
		fmt.Printf("it costs %.1f hydrogen\n", float64(plan.HydrogenFP3)/1000)
		if _, err := client.Send(move); err != nil {
			log.Fatal(err)
		}
	}
}
