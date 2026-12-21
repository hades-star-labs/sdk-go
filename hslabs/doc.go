// Package hslabs is the Go binding of the hslabs SDK (github.com/hades-star-labs/sdk): a program that plays Hades'
// Star as the game's own client does. It connects and logs in, reads the state the server sends as views, and sends
// orders as the game's UI does, each through the client's own checks. An order is a value, such as MoveShip;
// Client.Plan runs the game's checks on it and says what it costs, sending nothing, and Client.Send sends it. When
// the game would not take it, both return a *RefusedError with the game's reason.
//
// The SDK runs the game's own code from the user's copy of the game's library, and the game's runtime runs on one
// thread for the process's life: Open starts it from the game folder HSLABS_GAME names, or Start from the library's
// path. The package keeps that thread to itself: every function and method may be called from any goroutine, and
// each runs on the game thread in turn.
//
//	client, err := hslabs.Open("state") // the runtime starts from HSLABS_GAME, the game's folder
//	...
//	move := hslabs.MoveShip{Ship: ship, To: planet}
//	if _, err := client.Plan(move); err == nil {
//		_, err = client.Send(move)
//	}
//
// Only the SDK's stable tier is bound: there is no call that sends a raw message or command.
package hslabs
