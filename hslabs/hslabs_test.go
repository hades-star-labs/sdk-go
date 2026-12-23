package hslabs

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"
)

func TestErrorOfGivesEachResultItsError(t *testing.T) {
	for _, tc := range []struct {
		r    result
		want error
	}{
		{resultOK, nil},
		{resultSent, nil},
		{resultNotFound, ErrNotFound},
		{resultNoStar, ErrNoStar},
		{resultNotSent, ErrNotSent},
	} {
		if got := errorOf(tc.r, "why", ""); !errors.Is(got, tc.want) || (tc.want == nil) != (got == nil) {
			t.Errorf("errorOf(%d) = %v, want %v", tc.r, got, tc.want)
		}
	}
	var refused *RefusedError
	if err := errorOf(resultRefused, "not enough hydrogen", "TID_X"); !errors.As(err, &refused) {
		t.Fatalf("errorOf(refused) = %v, want a *RefusedError", err)
	}
	if refused.Reason != "not enough hydrogen" || refused.ReasonID != "TID_X" {
		t.Errorf("refusal = %+v, want the reason and its id", refused)
	}
	if err := errorOf(resultFailed, "broken", ""); err == nil || err.Error() != "hslabs: broken" {
		t.Errorf("errorOf(failed) = %v, want hslabs: broken", err)
	}
}

func TestAClosedClientReturnsErrClosed(t *testing.T) {
	var c Client
	if _, err := c.Plan(MoveShip{Ship: 1, To: 2}); !errors.Is(err, ErrClosed) {
		t.Errorf("Plan on a closed client = %v, want ErrClosed", err)
	}
	if _, err := c.ReadStar(); !errors.Is(err, ErrClosed) {
		t.Errorf("ReadStar on a closed client = %v, want ErrClosed", err)
	}
	c.Close() // closing a closed client does nothing
}

func TestLinkDeviceReturnsAtOnceWhenTheContextIsDone(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := LinkDevice(ctx, t.TempDir(), "ABCD"); !errors.Is(err, context.Canceled) {
		t.Errorf("LinkDevice = %v, want context.Canceled", err)
	}
}

// gameFolder is the user's copy of the game for the tests that run its code (HSLABS_GAME, as make test-game sets it).
func gameFolder(t *testing.T) string {
	t.Helper()
	dir := os.Getenv("HSLABS_GAME")
	if dir == "" {
		t.Skip("HSLABS_GAME is not set: make test-game GAME=<folder>")
	}
	return dir
}

// offlineState makes a state folder with the game's data tables and no account, so nothing can log in.
func offlineState(t *testing.T, game string) string {
	t.Helper()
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

// Open starts the runtime from HSLABS_GAME, which then runs on the package's game thread while Go collects garbage
// and recovers its own faults: many calls from many goroutines, with collection forced meanwhile, and a nil
// dereference on the game thread recovered.
func TestTheRuntimeStartsFromTheGameFolderAndSharesTheProcessWithGo(t *testing.T) {
	game := gameFolder(t)
	client, err := Open(offlineState(t, game))
	if err != nil {
		t.Fatalf("Open = %v, want nil", err)
	}
	defer client.Close()
	if client.HasAccount() {
		t.Fatal("HasAccount = true, want false: the offline state holds no account")
	}
	if err := client.Connect(); !errors.Is(err, ErrNoAccount) {
		t.Errorf("Connect = %v, want ErrNoAccount", err)
	}
	if _, err := client.ReadStar(); !errors.Is(err, ErrNoStar) {
		t.Errorf("ReadStar before a login = %v, want ErrNoStar", err)
	}
	if _, err := client.ReadDesigns(); !errors.Is(err, ErrNoStar) {
		t.Errorf("ReadDesigns before a login = %v, want ErrNoStar", err)
	}
	if _, err := client.Plan(MoveShip{Ship: 1, To: 2}); !errors.Is(err, ErrNoStar) {
		t.Errorf("Plan before a login = %v, want ErrNoStar", err)
	}

	stop := make(chan struct{})
	var collectors sync.WaitGroup
	for range 4 {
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
	for range 8 {
		callers.Add(1)
		go func() {
			defer callers.Done()
			for range 1000 {
				if client.HasAccount() {
					t.Error("HasAccount = true, want false")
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
	run(func() {
		defer func() { recovered = recover() != nil }()
		var p *int
		_ = *p
	})
	if !recovered {
		t.Fatal("a nil dereference on the game thread was not recovered")
	}
}

// Open sets the send gate only once the runtime runs: the SDK finds the game's messages by name to set it.
func TestOpenTakesALoggerAndASendGate(t *testing.T) {
	game := gameFolder(t)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	client, err := Open(offlineState(t, game), WithLogger(logger), WithSendGate(func(Message) bool { return false }))
	if err != nil {
		t.Fatalf("Open = %v, want nil", err)
	}
	client.Close()
}

func TestForecastNeedsAStarAndTickNeedsAForecast(t *testing.T) {
	game := gameFolder(t)
	client, err := Open(offlineState(t, game))
	if err != nil {
		t.Fatalf("Open = %v, want nil", err)
	}
	defer client.Close()
	if _, err := client.Forecast(); !errors.Is(err, ErrNoStar) {
		t.Errorf("Forecast with no star = %v, want ErrNoStar", err)
	}
	var refused *RefusedError
	if err := client.Tick(1, nil); !errors.As(err, &refused) {
		t.Errorf("Tick on a client = %v, want a refusal", err)
	}
	if err := client.RollCounter(1); !errors.As(err, &refused) {
		t.Errorf("RollCounter on a client = %v, want a refusal", err)
	}
}

func TestReplayTakesOnlyTheGamesMessages(t *testing.T) {
	game := gameFolder(t)
	client, err := Open(offlineState(t, game))
	if err != nil {
		t.Fatalf("Open = %v, want nil", err)
	}
	defer client.Close()
	if err := client.Replay([]byte{1}); !errors.Is(err, ErrNotFound) {
		t.Errorf("Replay of one byte = %v, want ErrNotFound", err)
	}
}

func TestCounterOfAClientInNoStarIsErrNoStar(t *testing.T) {
	game := gameFolder(t)
	client, err := Open(offlineState(t, game))
	if err != nil {
		t.Fatalf("Open = %v, want nil", err)
	}
	defer client.Close()
	if _, err := client.Counter(); !errors.Is(err, ErrNoStar) {
		t.Errorf("Counter = %v, want ErrNoStar", err)
	}
}
