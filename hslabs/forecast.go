package hslabs

/*
#include <hslabs.h>
extern int hslabsGoStep(void *context, int ticks);
*/
import "C"

import (
	"runtime/cgo"
	"unsafe"
)

// Forecast opens a forecast: a client on a copy of the star c is in now, played on by the star's own logic. Its
// orders and views work on the copy: Send schedules an order into the copy as the server would take it (the client's
// checks, the server's preparation, then the copy's next tick) and never sends it to the server, and returns a
// *RefusedError with the game's reason when the server would refuse it. The client's records of orders in flight are
// of the client's star and play no part. A forecast does not connect or visit, and what lives on the player
// (credits, crystals, research) stays as it is now. Close it before c. It returns ErrNoStar when c is in no star.
func (c *Client) Forecast() (*Client, error) {
	if c.c == nil {
		return nil, ErrClosed
	}
	forecast := &Client{forecast: true}
	var r C.hslabs_result
	run(func() { r = C.hslabs_open_forecast(c.c, &forecast.c) })
	if err := errorOf(result(r), "", ""); err != nil {
		return nil, err
	}
	return forecast, nil
}

// IsForecast reports whether c is a forecast.
func (c *Client) IsForecast() bool { return c.forecast }

// Tick plays a forecast's star on by ticks of its own logic, the orders scheduled for them run. step, when not nil,
// is called on the game thread after each tick with the ticks played so far, and stops the forecast there by
// returning false; it may read the forecast and send it orders. It returns a *RefusedError for a client that is not a
// forecast.
func (c *Client) Tick(ticks int, step func(played int) bool) error {
	if step == nil {
		_, err := c.call(func(o *C.hslabs_outcome) C.hslabs_result {
			return C.hslabs_tick_forecast(c.c, C.int(ticks), nil, nil, o)
		})
		return err
	}
	h := cgo.NewHandle(step)
	defer h.Delete()
	_, err := c.call(func(o *C.hslabs_outcome) C.hslabs_result {
		return C.hslabs_tick_forecast(c.c, C.int(ticks), (*[0]byte)(C.hslabsGoStep), unsafe.Pointer(&h), o)
	})
	return err
}

//export hslabsGoStep
func hslabsGoStep(context unsafe.Pointer, ticks C.int) C.int {
	step, ok := (*cgo.Handle)(context).Value().(func(int) bool)
	return cbool(ok && step(int(ticks)))
}

// RollCounter rolls a forecast's counter n times now, as the star rolls it: what is revealed or generated next is
// drawn from its value then. It returns a *RefusedError for a client that is not a forecast.
func (c *Client) RollCounter(n int) error {
	_, err := c.call(func(o *C.hslabs_outcome) C.hslabs_result { return C.hslabs_roll_counter(c.c, C.int(n), o) })
	return err
}

// RevealSector finishes now, on a forecast's star, the scan of sector (q, r) by the player's building scanner, as its
// count running out does: the sector is revealed from the counter's value now. It returns ErrNotFound for no building
// that scans sectors, and a *RefusedError for a client that is not a forecast.
func (c *Client) RevealSector(scanner ObjectID, q, r int) error {
	_, err := c.call(func(o *C.hslabs_outcome) C.hslabs_result {
		return C.hslabs_reveal_sector(c.c, C.int(scanner), C.int(q), C.int(r), o)
	})
	return err
}
