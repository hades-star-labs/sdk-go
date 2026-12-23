package hslabs

/*
#include <hslabs.h>
extern void hslabsGoListener(hslabs_connection_message *message, void *context);
*/
import "C"

import "unsafe"

// ConnectionMessage is a message the client sent or received, as the message listener gives it.
type ConnectionMessage struct {
	FromServer bool   // received; false for sent
	Type       int    // its type
	Name       string // its class, such as "LogicMessageSolarSystemData"; "unknown" for a type the game does not make
	// Bytes are its type then its body, as the client encrypts or decrypts it; nil when withheld. The body is in the
	// game build's own format, which the SDK does not keep stable.
	Bytes     []byte
	WireBytes int  // its size encrypted
	Withheld  bool // a message that carries a login (the login, the handshake, a new account, a device link)
}

var messageListener func(ConnectionMessage)

// SetMessageListener has listener called with every message the client sends and receives, for the whole process, a sent one
// only once the send gate let it through: for a program that records its sessions. listener runs on the connection's
// threads: it must not block for long or call the client. A nil listener stops the calls.
func SetMessageListener(listener func(ConnectionMessage)) {
	callbacks.Lock()
	messageListener = listener
	callbacks.Unlock()
	if listener != nil {
		C.hslabs_set_message_listener((*[0]byte)(C.hslabsGoListener), nil)
	} else {
		C.hslabs_set_message_listener(nil, nil)
	}
}

//export hslabsGoListener
func hslabsGoListener(m *C.hslabs_connection_message, _ unsafe.Pointer) {
	callbacks.Lock()
	listener := messageListener
	callbacks.Unlock()
	if listener == nil {
		return
	}
	message := ConnectionMessage{
		FromServer: m.from_server != 0, Type: int(m._type), Name: C.GoString(m.name), WireBytes: int(m.wire_bytes),
		Withheld: m.withheld != 0,
	}
	if m.size > 0 && m.bytes != nil {
		message.Bytes = C.GoBytes(unsafe.Pointer(m.bytes), m.size)
	}
	listener(message)
}
