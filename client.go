package hslabs

/*
#include <hslabs.h>
#include <stdlib.h>
*/
import "C"

import (
	"errors"
	"unsafe"
)

// Start loads the game's Android library (the user's own copy) and its name index, and starts the game's runtime on
// the package's game thread, for the process's life. index is "" to make the index from the library (under a second),
// or a names.tsv to read. Optional: without it, Open, LinkDevice and CreateAccount start the runtime from the game
// folder the environment's HSLABS_GAME names, its libHs.App.Android.so. Once per process, before anything else.
func Start(library, index string) error {
	var err error
	startOnce.Do(func() {
		cl := C.CString(library)
		defer C.free(unsafe.Pointer(cl))
		var ci *C.char // NULL: the index is made from the library
		if index != "" {
			ci = C.CString(index)
			defer C.free(unsafe.Pointer(ci))
		}
		var buf [512]C.char
		_ = run(func() {
			if C.hslabs_start(cl, ci, &buf[0], C.int(len(buf))) != 0 {
				err = errors.New("hslabs: " + C.GoString(&buf[0]))
			}
		})
	})
	return err
}

// Client is the game's client: a connection and its login.
type Client struct {
	c *C.hslabs_client
}

// Open opens a client on a state folder, starting the runtime from HSLABS_GAME when Start was not called: its data tables in <state>/csv and its account in <state>/login.info (written
// by LinkDevice or CreateAccount), or the login the environment gives in its place (HSLABS_ACCOUNT, or the file
// HSLABS_ACCOUNT_FILE names). reportAndroid: the client tells the server it runs on Android, as the game's Android
// build does; otherwise as the game's standalone build. One client at a time.
func Open(state string, reportAndroid bool) (*Client, error) {
	cs := C.CString(state)
	defer C.free(unsafe.Pointer(cs))
	client := &Client{}
	var outcome C.hslabs_outcome
	var result C.hslabs_result
	if err := run(func() { result = C.hslabs_open_client(cs, cbool(reportAndroid), &client.c, &outcome) }); err != nil {
		return nil, err
	}
	if result != C.HSLABS_OK {
		return nil, errors.New("hslabs: " + C.GoString(&outcome.reason[0]))
	}
	return client, nil
}

// Close leaves, when connected, and frees the client.
func (c *Client) Close() {
	if c.c == nil {
		return
	}
	_ = run(func() { C.hslabs_close_client(c.c) })
	c.c = nil
}

// HasAccount says whether the state folder holds an account the client can log in with.
func (c *Client) HasAccount() bool {
	var has C.int
	_ = run(func() { has = C.hslabs_has_account(c.c) })
	return has != 0
}

// Connect connects and logs in as the game's standalone build does. The login goes on in Step; State says how it
// went. Sent once connecting; NotFound when the folder holds no account; Refused when connected already.
func (c *Client) Connect() Outcome {
	return c.act(func(o *C.hslabs_outcome) C.hslabs_result { return C.hslabs_connect(c.c, o) })
}

// Step is one frame of the game's front end: at most one message from the server handled, the star ticked up to the
// server's latest checkpoint, the checksum the server asks for sent. Call it about every frame (16 ms).
func (c *Client) Step() { _ = run(func() { C.hslabs_step(c.c) }) }

// Connection is the client's connection.
type Connection struct {
	Connected       bool   // Connect was called and the client has not left
	LoggedIn        bool   // the server took the login
	StarsLoaded     int    // how many stars' data the client has taken
	InTransition    bool   // on its way to another star
	Star            int64  // the star the client is in, or 0
	QuantumStar     int64  // the corporation's Quantum Star, once the server has said, or 0
	Lost            bool   // the server ended the connection or it failed: close the client
	LostReason      int    // the game's code for why
	LostFinal       bool   // connecting again would not help, or would take the account from whoever plays it
	Maintenance     bool   // the server is in maintenance
	ReloadRequested bool   // the server sent new data tables: close the client and open it again
	LostText        string // the reason in words
}

// InAStar says whether the client is logged in and settled in a star, ready to read and act.
func (s Connection) InAStar() bool { return s.LoggedIn && s.Star != 0 && !s.InTransition }

// State is the connection's state now.
func (c *Client) State() Connection {
	var s C.hslabs_connection
	_ = run(func() { C.hslabs_connection_state(c.c, &s) })
	return Connection{
		Connected: s.connected != 0, LoggedIn: s.logged_in != 0, StarsLoaded: int(s.stars_loaded),
		InTransition: s.in_transition != 0, Star: int64(s.star), QuantumStar: int64(s.quantum_star),
		Lost: s.lost != 0, LostReason: int(s.lost_reason), LostFinal: s.lost_final != 0,
		Maintenance: s.maintenance != 0, ReloadRequested: s.reload_requested != 0, LostText: C.GoString(&s.lost_text[0]),
	}
}

// VisitStar visits a star, as the game's star map does: the client leaves the star it is in and opens the other.
// Step until State shows the new star, then read it.
func (c *Client) VisitStar(star int64, send bool) Outcome {
	return c.act(func(o *C.hslabs_outcome) C.hslabs_result {
		return C.hslabs_visit_star(c.c, C.int64_t(star), cbool(send), o)
	})
}

// act runs an action on the game thread and gives its outcome.
func (c *Client) act(call func(*C.hslabs_outcome) C.hslabs_result) Outcome {
	if c.c == nil {
		return failed(errors.New("the client is closed"))
	}
	var o C.hslabs_outcome
	if err := run(func() { call(&o) }); err != nil {
		return failed(err)
	}
	return outcomeOf(&o)
}
