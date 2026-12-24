package hslabs

/*
#include <hslabs.h>
*/
import "C"

import "time"

// FastForward is a fast-forward of a star as the client makes it on arriving, the star sent being as it was saved: the
// game's own code working out the time nobody was logged in.
type FastForward struct {
	Star    StarID
	Arrived time.Time // the program's clock; zero for a rebuilt star's, whose arrival its recording gives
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
		taken = fastForwardOf(kept)
	})
	if err := errorOf(result(r), "", ""); err != nil {
		return nil, err
	}
	return &taken, nil
}

// fastForwardOf reads a fast-forward handle. It runs on the game's thread.
func fastForwardOf(kept *C.hslabs_fast_forward) FastForward {
	var star, arrived C.int64_t
	var seconds, steps, states C.int
	C.hslabs_fast_forward_info(kept, &star, &arrived, &seconds, &steps, &states)
	read := FastForward{Star: StarID(star), Seconds: int(seconds), Steps: int(steps)}
	if arrived != 0 {
		read.Arrived = time.UnixMilli(int64(arrived)).UTC()
	}
	for i := range int(states) {
		var secondsIn C.int
		var view *C.hslabs_star_view
		if C.hslabs_fast_forward_state(kept, C.int(i), &secondsIn, &view) != C.HSLABS_OK {
			continue
		}
		read.States = append(read.States, FastForwardState{SecondsIn: int(secondsIn), Star: readStar(view)})
		C.hslabs_free_star(view)
	}
	return read
}
