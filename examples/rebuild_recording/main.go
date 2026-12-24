// rebuild_recording rebuilds the first star a recording arrives in, offline, and checks it against the client: it loads
// the star's snapshot, schedules the orders the server confirmed, plays it on tick by tick and compares its checksum
// with each one the client sent. Nothing connects. The recording is a folder of messages, one a file in order, as
// examples/record_messages keeps them. The runtime starts from the game's folder, which HSLABS_GAME names; the state
// folder's csv/ holds the data tables the recording was made with.
//
//	HSLABS_GAME=<game folder> rebuild_recording <state folder> <recording folder>
package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/hades-star-labs/sdk-go/hslabs"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: HSLABS_GAME=<game folder> rebuild_recording <state folder> <recording folder>")
		os.Exit(2)
	}
	matched, err := rebuild(os.Args[1], os.Args[2])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if !matched {
		os.Exit(1)
	}
}

func rebuild(state, folder string) (bool, error) {
	// A client that never connects: it loads the data tables the star is set up on.
	tables, err := hslabs.Open(state)
	if err != nil {
		return false, err
	}
	defer tables.Close()

	files, err := filepath.Glob(filepath.Join(folder, "*.bin"))
	if err != nil {
		return false, err
	}
	slices.Sort(files)
	var snapshot []byte
	var star hslabs.StarID
	var orders [][]byte
	clientChecksums := map[int]int{} // tick: the client's checksum
	for _, file := range files {
		b, err := os.ReadFile(file) //nolint:gosec // a recording the caller names
		if err != nil {
			return false, err
		}
		m, err := hslabs.ReadRecordedMessage(b)
		if err != nil {
			return false, err
		}
		if m.Kind == hslabs.RecordedStarData {
			if star != 0 {
				break // the next star: this example rebuilds the first only
			}
			snapshot, star = b, m.Star
			continue
		}
		if star == 0 || m.Star != star {
			continue
		}
		switch m.Kind {
		case hslabs.RecordedScheduledOrders:
			orders = append(orders, b)
		case hslabs.RecordedClientTurn:
			clientChecksums[m.Subtick] = m.Checksum
		}
	}
	if snapshot == nil {
		return false, errors.New("no star in the recording")
	}

	rebuilt, err := hslabs.LoadRebuiltStar(snapshot)
	if err != nil {
		return false, err
	}
	defer rebuilt.Close()
	for _, message := range orders {
		if _, _, err := rebuilt.Schedule(message); err != nil { // those for passed ticks are left out
			return false, err
		}
	}
	start, end := rebuilt.Subtick(), rebuilt.Subtick()
	for tick := range clientChecksums {
		end = max(end, tick)
	}
	fmt.Printf("star %d from tick %d to %d\n", rebuilt.ID(), start, end)
	compared, matched := 0, 0
	for {
		if client, ok := clientChecksums[rebuilt.Subtick()]; ok {
			compared++
			if rebuilt.Checksum() == client {
				matched++
			} else {
				fmt.Printf("  tick %d: the client's checksum differs\n", rebuilt.Subtick())
			}
		}
		if rebuilt.Subtick() >= end {
			break
		}
		for _, order := range rebuilt.Due() {
			if !order.Runs {
				fmt.Printf("  tick %d: the star skips %s\n", order.Subtick, order.Class)
			}
		}
		if err := rebuilt.Tick(); err != nil {
			return false, err
		}
	}
	fmt.Printf("%d of %d checksums match, over %d s of the star\n", matched, compared,
		(end-start)/hslabs.TicksPerSecond())
	return compared == matched, nil
}
