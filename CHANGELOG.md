# Changelog

All notable changes to this project are documented in this file. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the project uses
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- The Go binding of the SDK's stable C API: the client and its connection, every action, the star and player views,
  the log and the send gate, linking a device and creating an account.
- Every call runs on one game thread kept by the package, so any goroutine may call it.
- Linking needs only the SDK's `libhslabs.so`, and `Open` starts the runtime from the game folder `HSLABS_GAME`
  names, so `Start` is optional; the folder needs only the game's library, as the SDK makes the name index from it.
- A test that the game's runtime and Go share a process, and an example that prints your star.
