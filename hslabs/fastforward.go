package hslabs

/*
#include <hslabs.h>
*/
import "C"

import "time"

// FastForward is a fast-forward of the player's own star as the client made it on arriving, the star sent being as it
// was saved: the game's own code working out the time nobody was logged in.
type FastForward struct {
	Star    StarID
	Arrived time.Time // the program's clock
	Seconds int       // fast-forwarded
	Steps   int
	// States are the star at the save, after a step at most every five minutes of the star's time, and at the arrival.
	States []FastForwardState
}

// FastForwardState is the star at a point of a fast-forward, SecondsIn seconds into it.
type FastForwardState struct {
	SecondsIn int
	Star      *Star
}

// RecordFastForwards records each fast-forward the client makes of its player's own star on arriving while on;
// TakeFastForward gives each.
func (c *Client) RecordFastForwards(on bool) {
	if c.c == nil {
		return
	}
	run(func() { C.hslabs_record_fast_forwards(c.c, cbool(on)) })
}

// TakeFastForward takes the first fast-forward recorded and not yet taken. It returns ErrNotFound when there is none.
func (c *Client) TakeFastForward() (*FastForward, error) {
	if c.c == nil {
		return nil, ErrClosed
	}
	var taken FastForward
	var r C.hslabs_result
	run(func() {
		var kept *C.hslabs_fast_forward
		r = C.hslabs_take_fast_forward(c.c, &kept)
		if r != C.HSLABS_OK {
			return
		}
		defer C.hslabs_free_fast_forward(kept)
		var star, arrived C.int64_t
		var seconds, steps, states C.int
		C.hslabs_fast_forward_info(kept, &star, &arrived, &seconds, &steps, &states)
		taken = FastForward{
			Star: StarID(star), Arrived: time.UnixMilli(int64(arrived)).UTC(), Seconds: int(seconds), Steps: int(steps),
		}
		for i := range int(states) {
			var secondsIn C.int
			var view *C.hslabs_star_view
			if C.hslabs_fast_forward_state(kept, C.int(i), &secondsIn, &view) != C.HSLABS_OK {
				continue
			}
			taken.States = append(taken.States, FastForwardState{SecondsIn: int(secondsIn), Star: readStar(view)})
			C.hslabs_free_star(view)
		}
	})
	if err := errorOf(result(r), "", ""); err != nil {
		return nil, err
	}
	return &taken, nil
}
