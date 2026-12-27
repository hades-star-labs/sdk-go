package hslabs

/*
#include <hslabs.h>
extern void hslabsGoLog(char *line, int fromClient, void *context);
extern int hslabsGoGate(hslabs_message *message, void *context);
extern int hslabsGoStop(void *context);
*/
import "C"

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"unsafe"
)

// Option is an option of Open.
type Option func(*options)

type options struct {
	reportAndroid bool
	logger        *slog.Logger
	sendGate      func(Message) bool
}

// ReportAndroid has the client tell the server it runs on Android, as the game's Android build does; without it, as
// the game's standalone build.
func ReportAndroid() Option { return func(o *options) { o.reportAndroid = true } }

// WithLogger sends the library's log to logger, at Info, while the client is open: each line with its time in UTC
// first, and a "client" attribute, true for a line from the game's client rather than the library. Without it, the
// library writes its log to standard output.
func WithLogger(logger *slog.Logger) Option { return func(o *options) { o.logger = logger } }

// WithSendGate lets each message the client is about to send go out only when gate returns true, while the client is
// open. gate runs on the connection's thread: it must not block or call the client.
func WithSendGate(gate func(Message) bool) Option { return func(o *options) { o.sendGate = gate } }

// Message is a message the client is about to send, as the send gate sees it.
type Message struct {
	Type    int      // its type
	Name    string   // its class, such as "LogicMessageAddCommand"
	Command string   // for an order, its type, such as "SetStaticObjectWaypoint"; "" for other messages
	Target  ObjectID // for an order, the object the game names for it, such as a moved ship; None when none
}

// The log and the send gate are the C API's, for the whole process: they are the open client's.
var (
	callbacks   sync.Mutex
	logger      *slog.Logger
	sendGate    func(Message) bool
	stopContext context.Context
)

// useLog makes o's log the library's. On the game thread.
func useLog(o options) {
	callbacks.Lock()
	logger = o.logger
	callbacks.Unlock()
	if o.logger != nil {
		C.hslabs_set_log((*[0]byte)(C.hslabsGoLog), nil)
	} else {
		C.hslabs_set_log(nil, nil)
	}
}

// useSendGate makes o's send gate the library's. On the game thread, with the runtime started: the SDK finds the
// game's messages by name to set it.
func useSendGate(o options) {
	callbacks.Lock()
	sendGate = o.sendGate
	callbacks.Unlock()
	if o.sendGate != nil {
		C.hslabs_set_send_gate((*[0]byte)(C.hslabsGoGate), nil)
	} else {
		C.hslabs_set_send_gate(nil, nil)
	}
}

//export hslabsGoLog
func hslabsGoLog(line *C.char, fromClient C.int, _ unsafe.Pointer) {
	callbacks.Lock()
	l := logger
	callbacks.Unlock()
	if l != nil {
		l.Info(C.GoString(line), slog.Bool("client", fromClient != 0))
	}
}

//export hslabsGoGate
func hslabsGoGate(m *C.hslabs_message, _ unsafe.Pointer) C.int {
	callbacks.Lock()
	gate := sendGate
	callbacks.Unlock()
	if gate == nil {
		return 1
	}
	return cbool(gate(Message{
		Type: int(m._type), Name: C.GoString(m.name), Command: C.GoString(m.command),
		Target: ObjectID(m.target),
	}))
}

//export hslabsGoStop
func hslabsGoStop(_ unsafe.Pointer) C.int {
	callbacks.Lock()
	ctx := stopContext
	callbacks.Unlock()
	return cbool(ctx != nil && ctx.Err() != nil)
}

// accountCall runs the C call of LinkDevice, CreateAccount or SignInWithSteamTicket, stopped when ctx is done.
func accountCall(ctx context.Context, call func(stop *[0]byte, buf *C.char, size C.int) C.int) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	callbacks.Lock()
	stopContext = ctx
	callbacks.Unlock()
	defer func() {
		callbacks.Lock()
		stopContext = nil
		callbacks.Unlock()
	}()
	var buf [512]C.char
	var r C.int
	run(func() { r = call((*[0]byte)(C.hslabsGoStop), &buf[0], C.int(len(buf))) })
	if r == 0 {
		return nil
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return errors.New("hslabs: " + C.GoString(&buf[0]))
}
