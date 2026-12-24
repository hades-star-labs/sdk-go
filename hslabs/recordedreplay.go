package hslabs

/*
#include <hslabs.h>
*/
import "C"

import "time"

// StarReplay is a star's replay as RecordReplay records it.
type StarReplay struct {
	Star  StarID
	Clock time.Duration // how long it has recorded
	// JSON is the replay, in the replay format of the game's C# capture tool: the hex map and objects, a frame every
	// five ticks with each ship and rocket, and the rockets' ends.
	JSON []byte
}

// RecordReplay records a replay of the client's star while on, sampled at each of its ticks as the game's own code
// ticks it, and started again whenever the client's star changes; frames older than keep are dropped as ReadReplay
// reads it (0 keeps them all). It sends nothing.
func (c *Client) RecordReplay(on bool, keep time.Duration) {
	if c.c == nil {
		return
	}
	run(func() { C.hslabs_record_replay(c.c, cbool(on), C.double(keep.Seconds())) })
}

// ReadReplay reads the replay recorded so far. It returns ErrNotFound while RecordReplay is off or before the client's
// star has ticked.
func (c *Client) ReadReplay() (*StarReplay, error) {
	return c.readStarReplay(false)
}

// ReadReplayNow gives one frame of the client's star as it is now (a forecast's copy on a forecast), with no
// recording; its clock is 0. It returns ErrNoStar when the client is in no star.
func (c *Client) ReadReplayNow() (*StarReplay, error) {
	return c.readStarReplay(true)
}

func (c *Client) readStarReplay(now bool) (*StarReplay, error) {
	if c.c == nil {
		return nil, ErrClosed
	}
	var replay StarReplay
	var r C.hslabs_result
	run(func() {
		var read *C.hslabs_replay
		if now {
			r = C.hslabs_read_replay_now(c.c, &read)
		} else {
			r = C.hslabs_read_replay(c.c, &read)
		}
		if r != C.HSLABS_OK {
			return
		}
		defer C.hslabs_free_replay(read)
		replay = replayOf(read)
	})
	if err := errorOf(result(r), "", ""); err != nil {
		return nil, err
	}
	return &replay, nil
}

// replayOf reads a replay handle. It runs on the game's thread.
func replayOf(read *C.hslabs_replay) StarReplay {
	var star C.int64_t
	var clock C.double
	C.hslabs_replay_info(read, &star, &clock)
	return StarReplay{
		Star: StarID(star), Clock: time.Duration(float64(clock) * float64(time.Second)),
		JSON: []byte(C.GoString(C.hslabs_replay_json(read))),
	}
}
