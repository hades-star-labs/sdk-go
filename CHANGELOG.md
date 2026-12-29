# Changelog

All notable changes to this project are documented in this file. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the project uses
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- The star system's and the corporation's chat (`Client.ReadChat`), and sending a line to either page as the chat window's
  send button does (`SendChat`).
- `SignInWithSteamTicket`: signs in to the account bound to a Steam account with a Steam login ticket, as the game's
  Steam build does, and saves its login in the state folder.
- `Star.Name`: the star's own name, as the HUD's star panel shows it.
- `ReadInfo`: the rows of a planet's or building's info screen, as the game's info dialog lists them, each with its
  value now and at the next level.
- `Outcome.Seconds` gives how long a planet's or building's upgrade takes.
- `Module.NeedsTarget`: its button asks for a target first.
- `Ship.SlotTypes`: the type of each of the ship's module slots, empty ones included.

## [0.1.0] - 2026-12-27

The first release, binding hslabs 0.2.0.

### Added
- Package `hslabs/sim`, the SDK's local simulation: forecasts with their own copy of the player, and changes to a
  forecast only the server makes of a real star: credits, hydrogen, shipments (also set aside and landed again, as
  another player's transport would), artifacts, saved designs, finished buildings, the research queue and time away.
- `HoldsStartupKey` and `StartupKeyFingerprint`: check data for the client's startup key, which the SDK never gives out.
- `ExportAccount`: the account in a state folder as `<account id>:<password>`, offline.
- `Outcome.Command`: an order's command, as `Message.Command` names it.
- `SetProjectileWaypoint`, a Delta Rocket's add-waypoint button.
- `ActivateStarHarvester` and `SetArtifactPermission`, the Star Harvester's button and the diplomacy panel's
  artifact switches.
- The corporation flagship's moves, route orders and modules, through `Move`, the route orders and
  `ActivateModule`, for its corporation's leader or a co-leader.
- `ActivateShipmentRelay`: the Shipment Relay's teleport of a sector's shipments, at a bonus level.
- `RushQuantumStarReveal` and `RefreshQuantumStarShip`: the Quantum Star's rush and refresh buttons.
- `CustomizePlanet` and `CustomizeStar`: changing a planet's or the star's look, as the customise screen does.
- `BuildShip`: building a ship at the shipyard, plain or to a saved design, as the build list does.
- `InstallModule` and `SwapModules`: fitting a ship's modules as the ship upgrade dialog does, a module plain or in
  its dark or light form, or taken out.
- Renaming a ship, a planet or a building, disbanding a ship, and switching a module's auto-activation
  (`RenameShip`, `RenameObject`, `DisbandShip`, `SetModuleAutoActivate`).
- A planet's orders: colonise, upgrade, and finish its colonising or upgrade at once (`ColonizePlanet`,
  `UpgradePlanet`, `FinishPlanetUpgradeNow`).
- Moving a building (`MoveBuilding`) and checking whether the game takes a place for a new building, apart from the
  build list's limits (`Client.CheckBuildingPlace`).
- Examples that forecast a scan, keep a session's messages, rebuild a kept session offline against the client's
  checksums and export a kept star or player message, and shorter examples in the package's documentation.
- A rebuilt star's fast-forward as its load makes it (`LoadRebuiltStarRecordingFastForward`, `FastForwardOnLoad`), and
  its replay as a rebuild plays it (`RecordReplay`, `SampleReplay`, `NoteReplayOrder`, `NoteReplayLoss`, `EndReplay`).
- Exporting a recorded star's or player's message as the game's C# capture tool does (`ExportRecordedMessage`).
- One frame of the client's star as a replay, a forecast's copy included (`ReadReplayNow`).
- A rebuilt star's players' corporations and the ships that leave it (`PlayerCorporation`, `RecordDepartures`,
  `TakeDepartures`), and reading a recorded answer of held orders (`ReadHeldOrders`).
- The fast-forward the client makes of its player's own star on arriving, step by step (`RecordFastForwards`,
  `TakeFastForward`).
- `AskForStarStatus`, `AskForHeldOrders` and `AskForMembers`, with `Client.WhiteStars`, `HeldOrders` and `MemberLevels`
  to read the answers; `Connection.StatusReceived` and `VisitRefused`; `Client.StopVisit`.
- `Client.RecordFights`, `TakeFightEvents` and `TakeFightTallies`: a fight's kills, losses, jumps and refreshes and each
  player's damage and hydrogen.
- `Client.TakeDepartures`, `ReadShipStates` and `PlayerCorporation`, and `Player.Corporation`: the ships that left
  the star and how, each ship's state as a rebuild follows it, and the corporations players are in.
- `Client.TablesChecksum`: the data tables' checksum the client sends the server when it connects.
- `Ship.DroneBay`, `Ship.DroneRoot` and `Module.LaunchesDrone`; `Client.SectorAt`, `DroneSectors` and `DesignHold`; `Outcome.Shipments`.
- `Object.ShipmentTimer`: the ticks to its next firing, its period and whether it makes shipments now.
- `Client.CrystalsForSeconds`: what speeding up a number of seconds costs in crystals.
- `CrystalsForSeconds`: the same from the game's tables with no client open, once a client has loaded them.
- `Client.RecordReplay` and `Client.ReadReplay`: a replay of the client's star, recorded at each tick.
- `Client.Leg`: a leg between two objects as the client flies it; `Object.Dock`, `HoldsShipments` and `FreeRoom`;
  `Ship.HydrogenPer5000` and `RushDiscount`;
  `Tables.HydrogenUnit`.
- `Client.MovePath`: the warp lane hubs a move would fly through, as the client's lane search gives them.
- `Client.Counter`: the star's generation counter read alone, for a loop that follows each roll.
- `Ship.Refittable`: whether a saved design can be put on the ship now, as the ship screen offers its refit.
- `Client.Replay`: a recorded login and star data put a client that never connected in that star, offline.
- Forecasts: `Client.Forecast`, a client on a copy of the star that orders and views work on, never sending to the
  server; `Tick`, `RollCounter` and `RevealSector` play it on.
- The views mining reads: `Sector.NextFieldTicks`, `Object.HydrogenLeftFP3`, `Miner.WaitingForStorage`,
  `Module.SpeedsMining` and `Module.Unlocked`, and `Ship.WhiteStarOnly`.
- The star and player views give what the Yellow Star's and Quantum Star's screens show: levels and timers, moons,
  shipment and hold details, the HUD's numbers, and a Quantum Star's data, gates, players, log and bases.
- `LoadRebuiltStar` and `ReadRecordedMessage`: a star set up from its snapshot message and played on offline with the
  orders the server confirmed.
- `SetMessageListener` gives every message the client sends and receives, for recording sessions.
- `Client.ReadTables` gives the game's tables a plan reads, and `Client.QuoteBuilding` what buying a building costs in
  the star now.
- The Go binding of the SDK's stable C API, as package `hslabs`: the client and its connection, every action as an
  order planned or sent, the star and player views, the log (to a `*slog.Logger`) and the send gate, linking a
  device and creating an account.
- The star view's warp lanes, buildings under construction, research slots and worn designs, and the player's saved
  designs (`ReadDesigns`).
- The star view's generation counter and Blue Star anomaly, each revealed sector's row of the sector table, each
  sector's planets, moons, asteroid fields and buildings, and the sector each object is in.
- Tests of the package's own copying against a stand-in for `libhslabs.so` (`make test-fake`): every order's
  arguments in the C API's order and every view field, with no game.
- `make lint` (golangci-lint) and `make vuln` (govulncheck), both run by `make check` and CI.
- Errors as Go errors: a refusal is a `*RefusedError` with the game's reason, and the rest are `errors.Is` values.
- Every call runs on one game thread kept by the package, so any goroutine may call it.
- Linking needs only the SDK's `libhslabs.so`, and `Open` starts the runtime from the game folder `HSLABS_GAME`
  names, so `Start` is optional; `Start` and the folder need only the game's library.
- A test that the game's runtime and Go share a process, and an example that prints your star.

### Changed
- Forecasts moved to package `hslabs/sim`: `Client.Forecast`, `IsForecast`, `Tick`, `RollCounter` and `RevealSector`
  are `sim.Forecast`, `IsForecast`, `Tick`, `RollCounter` and `RevealSector`.
- The linter checks more of Effective Go and Google's Go style guide: naming, doc comments, error names, method order.
- `Miner.MiningSector` is a `*Hex`, nil when the game names no sector for a Miner at work.

### Fixed
- The README lists everything the package binds.
- A call made while the game thread was busy with another goroutine's ran at once on the caller's thread; it now
  waits its turn on the game thread.

[0.1.0]: https://github.com/hades-star-labs/sdk-go/releases/tag/v0.1.0
