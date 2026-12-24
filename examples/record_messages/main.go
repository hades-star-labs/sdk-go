// record_messages logs in and keeps every message the client sends and receives for a while, one file each, for a
// program to read or rebuild the star from later (examples/rebuild_recording). Messages that carry a login are never
// given, so never kept. The runtime starts from the game's folder, which HSLABS_GAME names.
//
//	HSLABS_GAME=<game folder> record_messages <state folder> <out folder> <seconds>
package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"github.com/hades-star-labs/sdk-go/hslabs"
)

func main() {
	if len(os.Args) != 4 {
		fmt.Fprintln(os.Stderr, "usage: HSLABS_GAME=<game folder> record_messages <state folder> <out folder> <seconds>")
		os.Exit(2)
	}
	seconds, err := strconv.Atoi(os.Args[3])
	if err != nil {
		fail(err)
	}
	kept, err := record(os.Args[1], os.Args[2], time.Duration(seconds)*time.Second)
	if err != nil {
		fail(err)
	}
	fmt.Printf("kept %d messages in %s\n", kept, os.Args[2])
}

func record(state, folder string, how time.Duration) (int, error) {
	var mu sync.Mutex
	count := 0
	var failed error
	// The listener runs on the connection's threads: it must not call the client, and must not block for long. It is
	// set before connecting, so the login's answers and the first star are kept too.
	hslabs.SetMessageListener(func(m hslabs.ConnectionMessage) {
		if m.Withheld {
			return
		}
		mu.Lock()
		defer mu.Unlock()
		direction := "out"
		if m.FromServer {
			direction = "in"
		}
		name := filepath.Join(folder, fmt.Sprintf("%05d-%s-%s.bin", count, direction, m.Name))
		count++
		if err := os.WriteFile(name, m.Bytes, 0o600); err != nil && failed == nil { //nolint:gosec // in the folder the caller names, by the game's class name
			failed = err
		}
	})
	defer hslabs.SetMessageListener(nil)

	client, err := logIn(state)
	if err != nil {
		return 0, err
	}
	for end := time.Now().Add(how); time.Now().Before(end); {
		client.Step()
		time.Sleep(16 * time.Millisecond)
	}
	client.Close()
	mu.Lock()
	defer mu.Unlock()
	return count, failed
}

// logIn opens a client on the state folder and steps it until it is in a star: one step a frame, about two minutes
// at most.
func logIn(state string) (*hslabs.Client, error) {
	client, err := hslabs.Open(state)
	if err != nil {
		return nil, err
	}
	if err := client.Connect(); err != nil {
		client.Close()
		return nil, fmt.Errorf("not connecting: %w", err)
	}
	deadline := time.Now().Add(2 * time.Minute)
	for !client.State().InAStar() {
		if state := client.State(); state.Lost {
			client.Close()
			return nil, errors.New("connection lost: " + state.LostText)
		}
		if time.Now().After(deadline) {
			client.Close()
			return nil, errors.New("no star after two minutes")
		}
		client.Step()
		time.Sleep(16 * time.Millisecond)
	}
	return client, nil
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
