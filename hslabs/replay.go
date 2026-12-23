package hslabs

/*
#include <hslabs.h>
#include <stdlib.h>
*/
import "C"

// Replay hands c a message a recording kept (its bytes, as the message listener gave them), as its connection hands
// what it receives: a recorded login and star data put a client that never connected in that star, to read, plan on
// and forecast from. Only before Connect: a client that replayed a message stays offline, and Connect refuses it. It
// returns ErrNotFound for bytes that are no message of the game's, and a *RefusedError for a client that connected
// or a forecast.
func (c *Client) Replay(message []byte) error {
	_, err := c.call(func(o *C.hslabs_outcome) C.hslabs_result {
		if len(message) == 0 {
			return C.hslabs_replay_message(c.c, nil, 0, o)
		}
		bytes := C.CBytes(message)
		defer C.free(bytes)
		return C.hslabs_replay_message(c.c, (*C.uint8_t)(bytes), C.int(len(message)), o)
	})
	return err
}
