package hslabs

/*
#include <hslabs.h>
#include <stdlib.h>
extern void hslabsGoLog(char *line, int fromClient, void *context);
extern int hslabsGoGate(hslabs_message *message, void *context);
extern int hslabsGoStop(void *context);
*/
import "C"

import (
	"errors"
	"sync"
	"unsafe"
)

var (
	callbackLock sync.Mutex
	logSink      func(line string, fromClient bool)
	sendGate     func(Message) bool
	stopAsked    func() bool
)

// SetLog sends the library's log to sink in place of standard output: each line (its time in UTC first), and whether
// it comes from the game's client rather than the library. Nil puts standard output back.
func SetLog(sink func(line string, fromClient bool)) {
	callbackLock.Lock()
	logSink = sink
	callbackLock.Unlock()
	_ = run(func() {
		if sink == nil {
			C.hslabs_set_log(nil, nil)
		} else {
			C.hslabs_set_log((*[0]byte)(C.hslabsGoLog), nil)
		}
	})
}

//export hslabsGoLog
func hslabsGoLog(line *C.char, fromClient C.int, _ unsafe.Pointer) {
	callbackLock.Lock()
	sink := logSink
	callbackLock.Unlock()
	if sink != nil {
		sink(C.GoString(line), fromClient != 0)
	}
}

// Message is a message the client is about to send, as the send gate sees it.
type Message struct {
	Type    int    // its type
	Name    string // its class, such as "LogicMessageAddCommand"
	Command string // for an order, its type, such as "SetStaticObjectWaypoint"; "" for other messages
	Target  int    // for an order, the object the game names for it, such as a moved ship; -1 when none
}

// SetSendGate sets the send gate, for every client in the process: each message goes out only when gate returns
// true. It is called on the game thread, inside the call that sends; it must not call back into the package's
// actions. Nil lets everything through.
func SetSendGate(gate func(Message) bool) {
	callbackLock.Lock()
	sendGate = gate
	callbackLock.Unlock()
	_ = run(func() {
		if gate == nil {
			C.hslabs_set_send_gate(nil, nil)
		} else {
			C.hslabs_set_send_gate((*[0]byte)(C.hslabsGoGate), nil)
		}
	})
}

//export hslabsGoGate
func hslabsGoGate(m *C.hslabs_message, _ unsafe.Pointer) C.int {
	callbackLock.Lock()
	gate := sendGate
	callbackLock.Unlock()
	if gate == nil {
		return 1
	}
	return cbool(gate(Message{Type: int(m._type), Name: C.GoString(m.name), Command: C.GoString(m.command),
		Target: int(m.target)}))
}

//export hslabsGoStop
func hslabsGoStop(_ unsafe.Pointer) C.int {
	callbackLock.Lock()
	stop := stopAsked
	callbackLock.Unlock()
	return cbool(stop != nil && stop())
}

// accountCall runs LinkDevice's or CreateAccount's C call with stop as its stop callback.
func accountCall(stop func() bool, call func(stopFn *[0]byte, buf *C.char, size C.int) C.int) error {
	callbackLock.Lock()
	stopAsked = stop
	callbackLock.Unlock()
	defer func() { callbackLock.Lock(); stopAsked = nil; callbackLock.Unlock() }()
	var buf [512]C.char
	var result C.int
	if err := run(func() { result = call((*[0]byte)(C.hslabsGoStop), &buf[0], C.int(len(buf))) }); err != nil {
		return err
	}
	if result != 0 {
		return errors.New("hslabs: " + C.GoString(&buf[0]))
	}
	return nil
}

// LinkDevice links an account from the Link Device code the game shows on it, writing <state>/login.info. Blocks until
// linked, refused or stopped; stop, when not nil, is asked now and then from another thread, and stops it by returning
// true. Not while a client is open.
func LinkDevice(state, code string, stop func() bool) error {
	cs, cc := C.CString(state), C.CString(code)
	defer C.free(unsafe.Pointer(cs))
	defer C.free(unsafe.Pointer(cc))
	return accountCall(stop, func(fn *[0]byte, buf *C.char, size C.int) C.int {
		return C.hslabs_link_device(cs, cc, fn, nil, buf, size)
	})
}

// CreateAccount makes a new account, as the game starts a new game, and writes its login to <state>/login.info. Blocks
// until made, failed or stopped; stop as for LinkDevice. Not while a client is open.
func CreateAccount(state string, stop func() bool) error {
	cs := C.CString(state)
	defer C.free(unsafe.Pointer(cs))
	return accountCall(stop, func(fn *[0]byte, buf *C.char, size C.int) C.int {
		return C.hslabs_create_account(cs, fn, nil, buf, size)
	})
}
