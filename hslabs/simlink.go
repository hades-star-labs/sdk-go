package hslabs

/*
#include <hslabs.h>
*/
import "C"

import (
	"unsafe"

	"github.com/hades-star-labs/sdk-go/hslabs/internal/simlink"
)

// Package sim's forecasts work on these clients' C clients, which it reaches through simlink.
func init() {
	simlink.Call = func(c any, f func(client, outcome unsafe.Pointer) int32) error {
		cl, _ := c.(*Client)
		if cl == nil {
			return ErrClosed
		}
		_, err := cl.call(func(o *C.hslabs_outcome) C.hslabs_result {
			return C.hslabs_result(f(unsafe.Pointer(cl.c), unsafe.Pointer(o)))
		})
		return err
	}
	simlink.Open = func(c any, f func(client unsafe.Pointer, forecast *unsafe.Pointer) int32) (any, error) {
		cl, _ := c.(*Client)
		if cl == nil || cl.c == nil {
			return nil, ErrClosed
		}
		forecast := &Client{forecast: true}
		var r int32
		run(func() {
			var made unsafe.Pointer
			r = f(unsafe.Pointer(cl.c), &made)
			forecast.c = (*C.hslabs_client)(made)
		})
		if err := errorOf(result(r), "", ""); err != nil {
			return nil, err
		}
		return forecast, nil
	}
	simlink.IsForecast = func(c any) bool {
		cl, _ := c.(*Client)
		return cl != nil && cl.forecast
	}
}
