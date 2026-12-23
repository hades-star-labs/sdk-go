//go:build hslabsfake

package hslabs

// What the stand-in library (testdata/fake) recorded, for the package's tests of its own copying: built only with the
// hslabsfake tag, against that library in place of the SDK's.

/*
#cgo CFLAGS: -I${SRCDIR}/../testdata/fake
#include "hslabs_fake.h"
#include <stdlib.h>
*/
import "C"

import "unsafe"

// fakeCall is the last call the stand-in library took.
type fakeCall struct {
	name string
	args []int64
	text string
	send bool
}

func fakeLast() fakeCall {
	c := C.hslabs_fake_last()
	call := fakeCall{name: C.GoString(&c.name[0]), text: C.GoString(&c.text[0]), send: c.send != 0}
	for i := 0; i < int(c.count); i++ {
		call.args = append(call.args, int64(c.args[i]))
	}
	return call
}

// fakeAnswer sets what the stand-in's next calls answer.
func fakeAnswer(r result, reason, reasonID string) {
	cr, ci := C.CString(reason), C.CString(reasonID)
	defer C.free(unsafe.Pointer(cr))
	defer C.free(unsafe.Pointer(ci))
	C.hslabs_fake_answer(C.hslabs_result(r), cr, ci)
}

// fakeGate runs the send gate set on a message; -1 with none set.
func fakeGate(typ int, name, command string, target int) int {
	cn, cc := C.CString(name), C.CString(command)
	defer C.free(unsafe.Pointer(cn))
	defer C.free(unsafe.Pointer(cc))
	return int(C.hslabs_fake_gate(C.int(typ), cn, cc, C.int(target)))
}

// fakeLog writes a line to the log set.
func fakeLog(line string, fromClient bool) {
	cl := C.CString(line)
	defer C.free(unsafe.Pointer(cl))
	C.hslabs_fake_log(cl, cbool(fromClient))
}

// fakeListen calls the message listener set with a message; -1 with none set.
func fakeListen(fromServer bool, typ int, name string, bytes []byte, wireBytes int, withheld bool) int {
	cn := C.CString(name)
	defer C.free(unsafe.Pointer(cn))
	var data *C.uint8_t
	if len(bytes) > 0 {
		data = (*C.uint8_t)(C.CBytes(bytes))
		defer C.free(unsafe.Pointer(data))
	}
	return int(C.hslabs_fake_listen(cbool(fromServer), C.int(typ), cn, data, C.int(len(bytes)), C.int(wireBytes),
		cbool(withheld)))
}

func fakeStopped() bool { return C.hslabs_fake_stopped() != 0 }
