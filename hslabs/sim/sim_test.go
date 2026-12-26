package sim

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/hades-star-labs/sdk-go/hslabs"
)

// gameFolder is the game folder HSLABS_GAME names, or skips the test: make test-game GAME=<folder>.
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

func TestForecastNeedsAStarAndTickNeedsAForecast(t *testing.T) {
	game := gameFolder(t)
	client, err := hslabs.Open(offlineState(t, game))
	if err != nil {
		t.Fatalf("Open = %v, want nil", err)
	}
	defer client.Close()
	if _, err := Forecast(client); !errors.Is(err, hslabs.ErrNoStar) {
		t.Errorf("Forecast with no star = %v, want ErrNoStar", err)
	}
	var refused *hslabs.RefusedError
	if err := Tick(client, 1, nil); !errors.As(err, &refused) {
		t.Errorf("Tick on a client = %v, want a refusal", err)
	}
	if err := RollCounter(client, 1); !errors.As(err, &refused) {
		t.Errorf("RollCounter on a client = %v, want a refusal", err)
	}
	if err := SetCredits(client, 1); !errors.As(err, &refused) {
		t.Errorf("SetCredits on a client = %v, want a refusal", err)
	}
}
