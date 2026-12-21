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

func fakeStopped() bool { return C.hslabs_fake_stopped() != 0 }
