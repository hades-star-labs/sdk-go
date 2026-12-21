package hslabs

// #include <hslabs.h>
import "C"

import "fmt"

// Result is what became of a call.
type Result int

const (
	Planned  Result = 0 // an action: the game's checks take it; nothing sent
	Sent     Result = 1 // sent to the server
	Refused  Result = 2 // the game would not send it: Outcome.Reason says why
	NotSent  Result = 3 // the game's checks took it, then the client did not send it
	NotFound Result = 4 // no such ship or object in the star the client is in
	NoStar   Result = 5 // the client is in no star, or not logged in
	Failed   Result = 6 // an error inside the library: Outcome.Reason says what
)

// OK is the result of a view read, the same value as Planned.
const OK = Planned

var resultNames = []string{"planned", "sent", "refused", "not sent", "not found", "no star", "failed"}

func (r Result) String() string {
	if r >= 0 && int(r) < len(resultNames) {
		return resultNames[r]
	}
	return fmt.Sprintf("result %d", int(r))
}

// Outcome is what became of an action, what it costs, or why it was refused or failed.
type Outcome struct {
	Result       Result
	HydrogenFP3  int    // what it costs, in thousandths of hydrogen
	Credits      int    // what it costs in credits
	Crystals     int    // what it costs in crystals
	Ships        int    // a jump: how many ships jump
	VisitsTarget bool   // a jump with follow: the program then visits the star jumped to
	TargetStar   int64  // a jump: the star it jumps to
	Seconds      int    // a scan: how long it takes
	Scanner      int    // a scan: the scanner's object id
	Reason       string // why it was refused or failed, in the game's words when it has them
	ReasonID     string // the game's text id for the refusal (TID_...), or empty
}

// OK says whether the action was planned or sent.
func (o Outcome) OK() bool { return o.Result == Planned || o.Result == Sent }

func outcomeOf(c *C.hslabs_outcome) Outcome {
	return Outcome{
		Result:       Result(c.result),
		HydrogenFP3:  int(c.hydrogen_fp3),
		Credits:      int(c.credits),
		Crystals:     int(c.crystals),
		Ships:        int(c.ships),
		VisitsTarget: c.visits_target != 0,
		TargetStar:   int64(c.target_star),
		Seconds:      int(c.seconds),
		Scanner:      int(c.scanner),
		Reason:       C.GoString(&c.reason[0]),
		ReasonID:     C.GoString(&c.reason_id[0]),
	}
}

func failed(err error) Outcome { return Outcome{Result: Failed, Reason: err.Error()} }

func cbool(b bool) C.int {
	if b {
		return 1
	}
	return 0
}
