// export_message exports a kept star or player message as the game's C# capture tool does beside a recording: a star's
// save data and a description of its sectors, planets, buildings, ships and bases, or the player's record, as JSON.
// Nothing connects. The runtime starts from the game's folder, which HSLABS_GAME names; the state folder's csv/ holds
// the data tables the message was kept with.
//
//	HSLABS_GAME=<game folder> export_message <state folder> <message file> <out prefix>
package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/hades-star-labs/sdk-go/hslabs"
)

func main() {
	if len(os.Args) != 4 {
		fmt.Fprintln(os.Stderr, "usage: HSLABS_GAME=<game folder> export_message <state folder> <message file> <out prefix>")
		os.Exit(2)
	}
	if err := export(os.Args[1], os.Args[2], os.Args[3]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func export(state, message, prefix string) error {
	tables, err := hslabs.Open(state) // never connects: the data tables
	if err != nil {
		return err
	}
	defer tables.Close()

	b, err := os.ReadFile(message) //nolint:gosec // a message the caller names
	if err != nil {
		return err
	}
	exported, err := hslabs.ExportRecordedMessage(b)
	if errors.Is(err, hslabs.ErrNotFound) {
		m, _ := hslabs.ReadRecordedMessage(b)
		return fmt.Errorf("neither a star's data nor the player's record: %s", m.Name)
	}
	if err != nil {
		return err
	}
	if err := os.WriteFile(prefix+".json", exported.JSON, 0o600); err != nil { //nolint:gosec // a path the caller names
		return err
	}
	if exported.Star {
		if err := os.WriteFile(prefix+".fb", exported.SaveData, 0o600); err != nil { //nolint:gosec // a path the caller names
			return err
		}
		fmt.Printf("wrote %s.json and .fb\n", prefix)
		return nil
	}
	fmt.Printf("wrote %s.json\n", prefix)
	return nil
}
