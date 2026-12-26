//go:build hslabsfake

package sim

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/hades-star-labs/sdk-go/hslabs"
)

// The package's own copying, against the stand-in library (make test-fake): each call's arguments reach its C
// function in order, and a client that is not a forecast is refused.

func TestForecastTicksWithItsStepAndClosesWithoutTheClientsGate(t *testing.T) {
	fakeAnswerOK()
	client, err := hslabs.Open("the state", hslabs.WithSendGate(func(hslabs.Message) bool { return true }))
	if err != nil {
		t.Fatalf("Open = %v, want nil", err)
	}
	defer client.Close()
	ahead, err := Forecast(client)
	if err != nil {
		t.Fatalf("Forecast = %v, want nil", err)
	}
	if !IsForecast(ahead) || IsForecast(client) {
		t.Error("IsForecast is wrong")
	}
	var played []int
	if err := Tick(ahead, 5, func(ticks int) bool {
		played = append(played, ticks)
		_, err := ahead.Send(hslabs.DepartNow{Ship: 3})
		return err == nil && ticks < 3
	}); err != nil {
		t.Fatalf("Tick = %v, want nil", err)
	}
	if !slices.Equal(played, []int{1, 2, 3}) {
		t.Errorf("the step saw %v, want 1, 2, 3", played)
	}
	if err := RevealSector(ahead, 9, -1, 2); err != nil {
		t.Fatalf("RevealSector = %v", err)
	}
	if got := fakeLast(); got.name != "sim_reveal_sector" || !slices.Equal(got.args, []int64{9, -1, 2}) {
		t.Errorf("sim_reveal_sector got %+v", got)
	}
	if err := RollCounter(ahead, 4); err != nil {
		t.Fatalf("RollCounter = %v", err)
	}
	var refused *hslabs.RefusedError
	if err := Tick(client, 1, nil); !errors.As(err, &refused) {
		t.Errorf("Tick on a client = %v, want a refusal", err)
	}
	ahead.Close()
	if fakeGate(1, "", "", 0) != 1 {
		t.Error("closing the forecast cleared the client's send gate")
	}
}

// A placed building's type and place reach the library, and its id comes back; a client that is not a forecast is
// refused with no id.
func TestPlaceBuildingGivesTheBuildingsID(t *testing.T) {
	fakeAnswerOK()
	client, err := hslabs.Open("state")
	if err != nil {
		t.Fatalf("Open = %v, want nil", err)
	}
	defer client.Close()
	ahead, err := Forecast(client)
	if err != nil {
		t.Fatalf("Forecast = %v, want nil", err)
	}
	defer ahead.Close()
	id, err := PlaceBuilding(ahead, "WarpLaneHub", hslabs.Point{X: 70, Y: -80})
	if err != nil || id != 4321 {
		t.Errorf("PlaceBuilding = %d, %v; want 4321, nil", id, err)
	}
	want := fakeCall{name: "sim_place_building", args: []int64{70, -80}, text: "WarpLaneHub"}
	if got := fakeLast(); got.name != want.name || !slices.Equal(got.args, want.args) || got.text != want.text {
		t.Errorf("the library got %+v, want %+v", got, want)
	}
	var refused *hslabs.RefusedError
	if id, err := PlaceBuilding(client, "WarpLaneHub", hslabs.Point{}); !errors.As(err, &refused) || id != hslabs.None {
		t.Errorf("PlaceBuilding on a client = %d, %v; want None and a refusal", id, err)
	}
}

// Each change reaches the library with its arguments in order, and is refused on a client that is not a forecast.
func TestEachChangeReachesTheLibraryWithItsArguments(t *testing.T) {
	fakeAnswerOK()
	client, err := hslabs.Open("state")
	if err != nil {
		t.Fatalf("Open = %v, want nil", err)
	}
	defer client.Close()
	ahead, err := Forecast(client)
	if err != nil {
		t.Fatalf("Forecast = %v, want nil", err)
	}
	defer ahead.Close()
	cases := []struct {
		name string
		do   func(*hslabs.Client) error
		args []int64
	}{
		{"sim_play_time_away", func(c *hslabs.Client) error { return PlayTimeAway(c, 2*time.Hour+500*time.Millisecond) }, []int64{7200}},
		{"sim_set_credits", func(c *hslabs.Client) error { return SetCredits(c, 1234) }, []int64{1234}},
		{"sim_add_credits", func(c *hslabs.Client) error { return AddCredits(c, 56) }, []int64{56}},
		{"sim_set_hydrogen", func(c *hslabs.Client) error { return SetHydrogen(c, 789) }, []int64{789}},
		{"sim_remove_design", func(c *hslabs.Client) error { return RemoveDesign(c, 4) }, []int64{4}},
		{"sim_add_shipment", func(c *hslabs.Client) error {
			return AddShipment(c, 11, NewShipment{ID: 12, Destination: 13, Reward: 14})
		}, []int64{11, 12, 13, 14}},
		{"sim_remove_shipment", func(c *hslabs.Client) error { return RemoveShipment(c, 21, 22) }, []int64{21, 22}},
		{"sim_set_shipment_aside", func(c *hslabs.Client) error { return SetShipmentAside(c, 71, 72) }, []int64{71, 72}},
		{"sim_land_shipment", func(c *hslabs.Client) error { return LandShipment(c, 81, 82) }, []int64{81, 82}},
		{"sim_move_shipment", func(c *hslabs.Client) error { return MoveShipment(c, 31, 32, 33) }, []int64{31, 32, 33}},
		{"sim_set_shipment_destination", func(c *hslabs.Client) error {
			return SetShipmentDestination(c, 41, 42, 43)
		}, []int64{41, 42, 43}},
		{"sim_set_artifact", func(c *hslabs.Client) error { return SetArtifact(c, 51, 52, 0, 3) }, []int64{51, 52, 0, 3}},
		{"sim_remove_waiting_artifact", func(c *hslabs.Client) error { return RemoveWaitingArtifact(c, 61) }, []int64{61}},
	}
	for _, tc := range cases {
		if err := tc.do(ahead); err != nil {
			t.Errorf("%s = %v, want nil", tc.name, err)
		}
		if got := fakeLast(); got.name != tc.name || !slices.Equal(got.args, tc.args) {
			t.Errorf("%s got %+v, want %v", tc.name, got, tc.args)
		}
		var refused *hslabs.RefusedError
		if err := tc.do(client); !errors.As(err, &refused) {
			t.Errorf("%s on a client = %v, want a refusal", tc.name, err)
		}
	}
	var nilClient *hslabs.Client
	if _, err := PlaceBuilding(nilClient, "WarpLaneHub", hslabs.Point{}); !errors.Is(err, hslabs.ErrClosed) {
		t.Errorf("PlaceBuilding on no client = %v, want ErrClosed", err)
	}
	if err := SetCredits(nilClient, 1); !errors.Is(err, hslabs.ErrClosed) {
		t.Errorf("SetCredits on no client = %v, want ErrClosed", err)
	}
}
