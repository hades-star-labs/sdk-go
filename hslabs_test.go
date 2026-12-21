package hslabs

import (
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"
)

func TestResultNames(t *testing.T) {
	if Refused.String() != "refused" || Result(9).String() != "result 9" {
		t.Fatalf("names: %v %v", Refused, Result(9))
	}
	if !(Outcome{Result: Sent}).OK() || (Outcome{Result: Refused}).OK() {
		t.Fatal("OK is planned or sent")
	}
}

func TestAClosedClientFails(t *testing.T) {
	if (&Client{}).Connect().Result != Failed {
		t.Fatal("a closed client fails")
	}
}

// gameFolder is the user's copy of the game for the tests that run its code (HSLABS_GAME, as make test-game sets it).
func gameFolder(t *testing.T) string {
	dir := os.Getenv("HSLABS_GAME")
	if dir == "" {
		t.Skip("HSLABS_GAME is not set: make test-game GAME=<folder>")
	}
	return dir
}

// A state folder with the game's data tables and no account, so nothing can log in.
func offlineState(t *testing.T, game string) string {
	state := t.TempDir()
	if err := os.MkdirAll(filepath.Join(state, "csv"), 0o755); err != nil {
		t.Fatal(err)
	}
	tables, _ := filepath.Glob(filepath.Join(game, "csv", "*.csv"))
	if len(tables) == 0 {
		tables, _ = filepath.Glob(filepath.Join(game, "tables", "csv", "*.csv"))
	}
	if len(tables) == 0 {
		t.Fatal("no data tables in the game folder's csv/")
	}
	for _, table := range tables {
		data, err := os.ReadFile(table)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(state, "csv", filepath.Base(table)), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return state
}

// The runtime runs on the package's game thread while Go collects garbage and recovers its own faults: many calls
// from many goroutines, with collection forced meanwhile, and a nil dereference on the game thread recovered.
func TestTheGamesRuntimeSharesTheProcessWithGo(t *testing.T) {
	game := gameFolder(t)
	if err := Start(filepath.Join(game, "libHs.App.Android.so"), filepath.Join(game, "names.tsv")); err != nil {
		t.Fatal(err)
	}
	client, err := Open(offlineState(t, game), false)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	if client.HasAccount() {
		t.Fatal("the offline state holds no account")
	}
	if _, result := client.ReadStar(); result != NoStar {
		t.Fatalf("no star before a login, got %v", result)
	}
	if outcome := client.MoveShip(1, 2, false, false); outcome.Result != NoStar {
		t.Fatalf("no action before a login, got %v", outcome.Result)
	}

	stop := make(chan struct{})
	var collectors sync.WaitGroup
	for i := 0; i < 4; i++ {
		collectors.Add(1)
		go func() {
			defer collectors.Done()
			var keep [][]byte
			for {
				select {
				case <-stop:
					return
				default:
				}
				keep = append(keep, make([]byte, 64<<10))
				if len(keep) > 64 {
					keep = nil
					runtime.GC()
				}
			}
		}()
	}
	start := time.Now()
	var callers sync.WaitGroup
	for g := 0; g < 8; g++ {
		callers.Add(1)
		go func() {
			defer callers.Done()
			for i := 0; i < 1000; i++ {
				if client.HasAccount() {
					t.Error("an account appeared")
					return
				}
			}
		}()
	}
	callers.Wait()
	close(stop)
	collectors.Wait()
	t.Logf("8000 calls through the game thread in %v, collecting meanwhile", time.Since(start).Round(time.Millisecond))

	recovered := false
	_ = run(func() {
		defer func() { recovered = recover() != nil }()
		var p *int
		_ = *p
	})
	if !recovered {
		t.Fatal("a nil dereference on the game thread is Go's to recover")
	}
}
