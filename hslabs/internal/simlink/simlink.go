// Package simlink joins package sim to the clients of package hslabs, which keep their C client to themselves. Package
// hslabs sets it when it loads; nothing else uses it.
package simlink

import "unsafe"

// Set by package hslabs when it loads. c is a *hslabs.Client.
var (
	// Call runs f on the game's thread with c's C client (an hslabs_client *) and an hslabs_outcome to fill, and gives
	// the hslabs_result f returns as package hslabs's error for it: ErrClosed for a closed client.
	Call func(c any, f func(client, outcome unsafe.Pointer) int32) error
	// Open runs f on the game's thread with c's C client and where f puts a forecast's, and gives the forecast as a
	// *hslabs.Client, or the error for the hslabs_result f returns.
	Open func(c any, f func(client unsafe.Pointer, forecast *unsafe.Pointer) int32) (any, error)
	// IsForecast reports whether c is a forecast.
	IsForecast func(c any) bool
)
