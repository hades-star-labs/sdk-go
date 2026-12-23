# hslabs for Go

The Go binding of the [hslabs SDK](https://github.com/hades-star-labs/sdk): a library for programs that play Hades'
Star as its own client does. Connect and log in, read the state the server sends, and send orders as the game's UI
does, each through the client's own checks.

**Status: in development, before its first release.** The API follows the SDK's and changes with it. This version
builds against the SDK at the commit `third_party/sdk` pins.

```go
import "github.com/hades-star-labs/sdk-go/hslabs"

client, err := hslabs.Open("state") // starts the runtime from HSLABS_GAME, the game's folder
if err != nil {
	return err
}
defer client.Close()
if err := client.Connect(); err != nil {
	return err
}
for !client.State().InAStar() { // log in, stepping about every frame
	client.Step()
	time.Sleep(16 * time.Millisecond)
}

move := hslabs.MoveShip{Ship: ship, To: planet}
plan, err := client.Plan(move) // the game's checks and what it costs; nothing sent
var refused *hslabs.RefusedError
switch {
case errors.As(err, &refused):
	fmt.Println("the game says no:", refused.Reason)
case err != nil:
	return err
default:
	fmt.Printf("%.1f hydrogen\n", float64(plan.HydrogenFP3)/1000)
	_, err = client.Send(move)
}
```

## What it binds

The SDK's stable C API (`hslabs.h`), whole:

- **The client**: `Open` (and `Start`, optional), `Connect`, `Step`, `State`; `LinkDevice` and `CreateAccount` for
  the account, each taking a `context.Context`. `Open` takes options: `WithLogger` (a `*slog.Logger`),
  `WithSendGate` and `ReportAndroid`.
- **Orders**: one struct for each button that sends something, with named fields, such as `MoveShip{Ship, To}` or
  `ScanSector{Sector}`. `Client.Plan` runs the game's checks and gives what it costs, sending nothing;
  `Client.Send` sends it. The SDK's `docs/actions.md` lists the button each one matches.
- **Errors**: a refusal is a `*RefusedError` with the game's reason and text id; `ErrNoStar`, `ErrNotFound`,
  `ErrNotSent`, `ErrNoAccount` and `ErrClosed` are tested with `errors.Is`.
- **Views**: `ReadStar`, `ReadPlayer` and `ReadDesigns`, copied out into plain Go structs: the star's ships with
  their modules, cargo, routes, Miner programs and the saved designs they wear; its other objects with their
  shipments, stored artifacts, warp lanes, research slots and construction; its sectors; and the player's saved
  designs.
  Ids are typed (`ObjectID`, `StarID`, `PlayerID`, `ShipmentID`), and `None` is no object.
- **Forecasts**: `Client.Forecast` gives a client on a copy of the star, played on by the star's own logic; its
  orders and views work on the copy, and its orders never reach the server. `Tick` plays it on, with a step after
  each tick that may read it and send it orders; `RollCounter` and `RevealSector` roll its counter and finish a scan
  now.
- **Replaying a recording**: `Client.Replay` hands a client that never connected the messages a recording kept: a
  recorded login and star data put it in that star, offline.

The SDK's unstable tier (events, message taps, the runtime) is C++ only and not bound. There is no call that
sends a raw message or command.

## Threads

The game's runtime runs on one thread for the process's life. The package keeps that thread in one goroutine, locked
to it, and runs every call there: call anything from any goroutine. The send gate runs on the connection's thread:
it must not block or call the client.

## Building

The game's library is an Android (bionic) library for 64-bit ARM, so everything builds and runs in the SDK's build
image (an Android userland, in Docker, on an arm64 host), with Go added. Nothing runs on the host.

```
git clone --recurse-submodules https://github.com/hades-star-labs/sdk-go
make build                      the SDK's library, then the package and the examples into build/
make test                       the tests that need no game
make test-fake                  the package's own copying (every order's arguments, every view's fields), against
                                a stand-in for libhslabs.so (testdata/fake)
make test-game GAME=<folder>    the tests that run the game's code, offline: nothing connects
make lint                       golangci-lint (.golangci.yml)
make vuln                       govulncheck: known vulnerabilities in the code's call paths and dependencies
make check                      lint, vuln, go vet and the repository's own checks
```

GAME is a folder with your copy of the game's `libHs.App.Android.so` and the data tables in `csv/`; the SDK's
getting-started guide says how to get them.

In your own module, link the SDK's `libhslabs.so` (built by `make sdk` into `third_party/sdk/build`) as the Makefile
does: cgo with clang, its folder in `CGO_LDFLAGS` (`-L<folder>`), and at run time in `LD_LIBRARY_PATH`, beside the
build image's own entry (where the game's runtime finds ICU). `include/hslabs.h` is the SDK's header for the pinned
release, so the module builds without the submodule.

Set `HSLABS_GAME` to the folder holding the game's `libHs.App.Android.so` and `Open` starts the runtime from it;
`Start` takes the library's path instead.

`examples/print_star` logs in and prints your star.

## What it is not

- **Nothing of the game ships here.** No game library, data tables, decompiled code, keys or art.
- **Not affiliated with or endorsed by** the game's developer or publisher.

## Use at your own risk

This is a research project. Using a third-party client may break the game's terms of service, and an account may be
banned. You are responsible for how you use it. The software comes with no warranty (see LICENSE).

## Licence

MIT. See [LICENSE](LICENSE). The SDK in `third_party/sdk` has its own licence.
