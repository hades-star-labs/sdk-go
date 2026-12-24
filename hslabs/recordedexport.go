package hslabs

/*
#include <stdlib.h>
#include <hslabs.h>
*/
import "C"

import (
	"errors"
	"unsafe"
)

// RecordedExport is a recorded star's or player's message described as the game's C# capture tool exports it beside
// a recording.
type RecordedExport struct {
	Star     bool   // a star's data; else the player's record
	SaveData []byte // for a star: its save data, decompressed as the client loads it
	// JSON is the description, indented by two spaces: for a star, every sector with its planets, moons, buildings,
	// ships and their modules, Cerberus bases and wave; for the player, level, influence, economy, Red Star progress,
	// research and ship design levels, with contact details left out.
	JSON []byte
}

// ExportRecordedMessage exports a recorded star data or player update message (its type then its body, as the
// message listener gives them), loaded as the client loads it. It returns ErrNotFound for a message of another kind.
// It needs a client open, for the data tables.
func ExportRecordedMessage(b []byte) (*RecordedExport, error) {
	if len(b) == 0 {
		return nil, ErrNotFound
	}
	bytes := C.CBytes(b)
	defer C.free(bytes)
	var exported RecordedExport
	var r C.hslabs_result
	run(func() {
		var made *C.hslabs_recorded_export
		r = C.hslabs_export_recorded_message((*C.uint8_t)(bytes), C.int(len(b)), &made)
		if r != C.HSLABS_OK {
			return
		}
		defer C.hslabs_free_recorded_export(made)
		var star, size C.int
		C.hslabs_recorded_export_info(made, &star, &size)
		exported.Star = star != 0
		if size > 0 {
			exported.SaveData = C.GoBytes(unsafe.Pointer(C.hslabs_recorded_export_save_data(made)), size)
		}
		exported.JSON = []byte(C.GoString(C.hslabs_recorded_export_json(made)))
	})
	switch r {
	case C.HSLABS_OK:
		return &exported, nil
	case C.HSLABS_NOT_FOUND:
		return nil, ErrNotFound
	default:
		return nil, errors.New("hslabs: the message could not be exported")
	}
}
