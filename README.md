# hslabs for Go

The Go binding of the [hslabs SDK](https://github.com/hades-star-labs/sdk): a library for programs that play Hades'
Star as its own client does. Connect and log in, read the state the server sends, and send orders as the game's UI
does, each through the client's own checks.

**Status: in development, before its first release.** The API follows the SDK's and changes with it. This version
builds against the SDK at the commit `third_party/sdk` pins.

```go
import hslabs "github.com/hades-star-labs/sdk-go"

client, err := hslabs.Open("state", false)   // starts the runtime from HSLABS_GAME, the game's folder
client.Connect()
for !client.State().InAStar() {   // log in, stepping about every frame
	client.Step()
	time.Sleep(16 * time.Millisecond)
}
star, _ := client.ReadStar()
if plan := client.MoveShip(ship, planet, false, false); plan.OK() {
	client.MoveShip(ship, planet, false, true)
} else {
	fmt.Println("the game says no:", plan.Reason)
}
```

## What it binds

The SDK's stable C API (`hslabs.h`), whole:

- **The client**: `Open` (and `Start`, optional), `Connect`, `Step`, `State`, `VisitStar`; `LinkDevice` and `CreateAccount` for the
  account; `SetLog` and `SetSendGate`.
- **Actions**: one method for each button that sends something, with `send` last: false only plans (the game's
  checks, what it costs, its reason when it refuses), true sends. The SDK's `docs/actions.md` lists the button each
  one matches.
- **Views**: `ReadStar` and `ReadPlayer`, copied out into plain Go structs: the star's ships with their modules,
  cargo, routes and Miner programs, its other objects with their shipments and stored artifacts, and its sectors.

The SDK's unstable tier (events, message taps, forecasts, the runtime) is C++ only and not bound. There is no call that
sends a raw message or command.

## Threads

The game's runtime runs on one thread for the process's life. The package keeps that thread in one goroutine, locked
to it, and runs every call there: call anything from any goroutine. The log and the send gate are called on that
thread, inside the call that logs or sends; they must not call the package's actions.

## Building

The game's library is an Android (bionic) library for 64-bit ARM, so everything builds and runs in the SDK's build
image (an Android userland, in Docker, on an arm64 host), with Go added. Nothing runs on the host.

```
git clone --recurse-submodules https://github.com/hades-star-labs/sdk-go
make build                      the SDK's library, then the package and the examples into build/
make test                       the tests that need no game
make test-game GAME=<folder>    the tests that run the game's code, offline: nothing connects
make check                      gofmt, go vet and the repository's own checks
```

GAME is a folder with your copy of the game's `libHs.App.Android.so`, the `names.tsv` the SDK's name-index makes from
it, and the data tables in `csv/`; the SDK's getting-started guide says how to get them.

In your own module, link the SDK's `libhslabs.so` (built by `make sdk` into `third_party/sdk/build`) as the Makefile
does: cgo with clang, its folder in `CGO_LDFLAGS` (`-L<folder>`), and at run time in `LD_LIBRARY_PATH`, beside the
build image's own entry (where the game's runtime finds ICU). `include/hslabs.h` is the SDK's header for the pinned
release, so the module builds without the submodule.

Set `HSLABS_GAME` to the game's folder (`libHs.App.Android.so` and `names.tsv`) and `Open` starts the runtime from it;
`Start` gives the two paths instead.

`examples/print_star` logs in and prints your star.

## What it is not

- **Nothing of the game ships here.** No game library, symbol index, data tables, decompiled code, keys or art.
- **Not affiliated with or endorsed by** the game's developer or publisher.

## Use at your own risk

This is a research project. Using a third-party client may break the game's terms of service, and an account may be
banned. You are responsible for how you use it. The software comes with no warranty (see LICENSE).

## Licence

MIT. See [LICENSE](LICENSE). The SDK in `third_party/sdk` has its own licence.
