//go:build hslabsfake

package sim

// What the stand-in library (testdata/fake) recorded, for the package's tests of its own copying: built only with the
// hslabsfake tag, against that library in place of the SDK's.

/*
#cgo CFLAGS: -I${SRCDIR}/../../testdata/fake
#include "hslabs_fake.h"
#include <stdlib.h>
*/
import "C"

import "unsafe"

// fakeCall is the last call the stand-in library took: its name and integer arguments.
type fakeCall struct {
	name string
	args []int64
	text string
}

func fakeLast() fakeCall {
	c := C.hslabs_fake_last()
	call := fakeCall{name: C.GoString(&c.name[0]), text: C.GoString(&c.text[0])}
	for i := range int(c.count) {
		call.args = append(call.args, int64(c.args[i]))
	}
	return call
}

// fakeAnswerOK makes the stand-in's next calls answer HSLABS_OK.
func fakeAnswerOK() {
	empty := C.CString("")
	defer C.free(unsafe.Pointer(empty))
	C.hslabs_fake_answer(C.HSLABS_OK, empty, empty)
}

// fakeGate runs the send gate set, if any, on a message with these values; -1 with none set.
func fakeGate(typ int, name, command string, target int) int {
	cn, cc := C.CString(name), C.CString(command)
	defer C.free(unsafe.Pointer(cn))
	defer C.free(unsafe.Pointer(cc))
	return int(C.hslabs_fake_gate(C.int(typ), cn, cc, C.int(target)))
}
