// Package hslabs is the Go binding of the hslabs SDK (github.com/hades-star-labs/sdk): a program that plays Hades'
// Star as the game's own client does. It connects and logs in, reads the state the server sends as views, and sends
// orders as the game's UI does, each through the client's own checks: an action planned (send false) says whether the
// game would take it, what it costs, and the game's reason when not.
//
// The SDK runs the game's own code from the user's copy of the game's library, and the game's runtime runs on one
// thread for
// the process's life: Open starts it from the game folder HSLABS_GAME names, or Start from the paths given. The package
// keeps that thread to itself: every function and method may be called from any
// goroutine, and each runs on the game thread in turn.
//
//	client, err := hslabs.Open("state", false) // the runtime starts from HSLABS_GAME, the game's folder
//	client.Connect()
//	for !client.State().InAStar() {
//		client.Step()
//		time.Sleep(16 * time.Millisecond)
//	}
//	star, _ := client.ReadStar()
//	if plan := client.MoveShip(ship, planet, false, false); plan.OK() {
//		client.MoveShip(ship, planet, false, true)
//	}
//
// Only the SDK's stable tier is bound: there is no call that sends a raw message or command.
package hslabs
