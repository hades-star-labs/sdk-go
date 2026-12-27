package hslabs

/*
#include <hslabs.h>
#include <stdlib.h>
*/
import "C"

import (
	"context"
	"errors"
	"unsafe"
)

// Start loads the game's Android library (the user's own copy) and starts the game's runtime on the package's game
// thread, for the process's life. Optional: without it, Open, LinkDevice and CreateAccount start the runtime from the
// game folder the environment's HSLABS_GAME names, its libHs.App.Android.so. Once per process, before anything else;
// a second call does nothing and returns the first call's error.
func Start(library string) error {
	startOnce.Do(func() {
		cl := C.CString(library)
		defer C.free(unsafe.Pointer(cl))
		var buf [512]C.char
		run(func() {
			if C.hslabs_start(cl, &buf[0], C.int(len(buf))) != 0 {
				errStart = errors.New("hslabs: " + C.GoString(&buf[0]))
			}
		})
	})
	return errStart
}

// Client is the game's client: a connection and its login. One is open at a time.
type Client struct {
	c        *C.hslabs_client
	forecast bool
}

// Open opens a client on a state folder: its data tables in <state>/csv and its account in <state>/login.info (written
// by LinkDevice or CreateAccount), or the login the environment gives in its place (HSLABS_ACCOUNT, or the file
// HSLABS_ACCOUNT_FILE names). It starts the runtime from HSLABS_GAME when Start was not called.
func Open(state string, opts ...Option) (*Client, error) {
	var o options
	for _, opt := range opts {
		opt(&o)
	}
	cs := C.CString(state)
	defer C.free(unsafe.Pointer(cs))
	client := &Client{}
	var outcome C.hslabs_outcome
	var r C.hslabs_result
	run(func() {
		useLog(o)
		r = C.hslabs_open_client(cs, cbool(o.reportAndroid), &client.c, &outcome)
		if r == C.HSLABS_OK {
			useSendGate(o)
		} else {
			useLog(options{})
		}
	})
	if err := errorOf(result(r), C.GoString(&outcome.reason[0]), C.GoString(&outcome.reason_id[0])); err != nil {
		return nil, err
	}
	return client, nil
}

// Close leaves, when connected, and frees the client; a forecast it frees alone. Closing a closed client does
// nothing.
func (c *Client) Close() {
	if c.c == nil {
		return
	}
	run(func() {
		C.hslabs_close_client(c.c)
		if !c.forecast {
			useSendGate(options{})
			useLog(options{})
		}
	})
	c.c = nil
}

// HasAccount reports whether the state folder, or the environment, holds an account the client can log in with.
func (c *Client) HasAccount() bool {
	if c.c == nil {
		return false
	}
	var has C.int
	run(func() { has = C.hslabs_has_account(c.c) })
	return has != 0
}

// Connect connects and logs in, as the game's standalone build does. The login goes on in Step; State shows how it
// went. It returns ErrNoAccount when there is no account, and a *RefusedError when the client is connected already.
func (c *Client) Connect() error {
	_, err := c.call(func(o *C.hslabs_outcome) C.hslabs_result { return C.hslabs_connect(c.c, o) })
	if errors.Is(err, ErrNotFound) {
		return ErrNoAccount
	}
	return err
}

// Step is one frame of the game's front end: at most one message from the server handled, the star ticked up to the
// server's latest checkpoint, the checksum the server asks for sent. Call it about every frame (16 ms).
func (c *Client) Step() {
	if c.c == nil {
		return
	}
	run(func() { C.hslabs_step(c.c) })
}

// Connection is the client's connection.
type Connection struct {
	Connected       bool   // Connect was called and the client has not left
	LoggedIn        bool   // the server took the login
	StarsLoaded     int    // how many stars' data the client has taken
	InTransition    bool   // on its way to another star
	Star            StarID // the star the client is in, or 0
	QuantumStar     StarID // the corporation's Quantum Star, once the server has said, or 0
	Lost            bool   // the server ended the connection or it failed: close the client
	LostReason      int    // the game's code for why
	LostFinal       bool   // connecting again would not help, or would take the account from whoever plays it
	Maintenance     bool   // the server is in maintenance
	ReloadRequested bool   // the server sent new data tables: close the client and open it again
	LostText        string // the reason in words
	StatusReceived  bool   // the server has sent the corporation's star status (AskForStarStatus asks)
	VisitRefused    bool   // the server would not open the star last visited
}

// InAStar reports whether the client is logged in and settled in a star, ready to read and act.
func (s Connection) InAStar() bool { return s.LoggedIn && s.Star != 0 && !s.InTransition }

// State is the connection's state now.
func (c *Client) State() Connection {
	if c.c == nil {
		return Connection{}
	}
	var s C.hslabs_connection
	run(func() { C.hslabs_connection_state(c.c, &s) })
	return Connection{
		Connected: s.connected != 0, LoggedIn: s.logged_in != 0, StarsLoaded: int(s.stars_loaded),
		InTransition: s.in_transition != 0, Star: StarID(s.star), QuantumStar: StarID(s.quantum_star),
		Lost: s.lost != 0, LostReason: int(s.lost_reason), LostFinal: s.lost_final != 0,
		Maintenance: s.maintenance != 0, ReloadRequested: s.reload_requested != 0, LostText: C.GoString(&s.lost_text[0]),
		StatusReceived: s.status_received != 0, VisitRefused: s.visit_refused != 0,
	}
}

// WhiteStars gives the White Stars the corporation is in, as the last star status gave them (AskForStarStatus asks).
func (c *Client) WhiteStars() []StarID {
	if c.c == nil {
		return nil
	}
	var s C.hslabs_connection
	run(func() { C.hslabs_connection_state(c.c, &s) })
	n := min(int(s.white_star_count), len(s.white_stars))
	if n <= 0 {
		return nil
	}
	stars := make([]StarID, 0, n)
	for _, star := range s.white_stars[:n] {
		stars = append(stars, StarID(star))
	}
	return stars
}

// Plan runs the game's own checks on an order and returns what it would cost, sending nothing. It returns a
// *RefusedError with the game's reason when the game would not send it, ErrNotFound when it names no ship or object
// of the star, and ErrNoStar when the client is in none.
func (c *Client) Plan(order Order) (Outcome, error) { return c.order(order, false) }

// Send runs the game's own checks on an order and, when they take it, sends it as the game's UI would. It returns
// the errors Plan does, and ErrNotSent when the send gate refused it.
func (c *Client) Send(order Order) (Outcome, error) { return c.order(order, true) }

func (c *Client) order(order Order, send bool) (Outcome, error) {
	return c.call(func(o *C.hslabs_outcome) C.hslabs_result { return order.call(c.c, cbool(send), o) })
}

// call runs a call of the C API on the game thread and gives its outcome and error.
func (c *Client) call(f func(*C.hslabs_outcome) C.hslabs_result) (Outcome, error) {
	if c.c == nil {
		return Outcome{}, ErrClosed
	}
	var o C.hslabs_outcome
	var r C.hslabs_result
	run(func() { r = f(&o) })
	return outcomeOf(&o), errorOf(result(r), C.GoString(&o.reason[0]), C.GoString(&o.reason_id[0]))
}

// LinkDevice links an account from the Link Device code the game shows on it, writing <state>/login.info. It blocks
// until linked, refused or ctx is done. Not while a client is open.
func LinkDevice(ctx context.Context, state, code string) error {
	cs, cc := C.CString(state), C.CString(code)
	defer C.free(unsafe.Pointer(cs))
	defer C.free(unsafe.Pointer(cc))
	return accountCall(ctx, func(stop *[0]byte, buf *C.char, size C.int) C.int {
		return C.hslabs_link_device(cs, cc, stop, nil, buf, size)
	})
}

// ExportAccount gives the account in <state>/login.info as "<account id>:<password>", offline, for a program to be
// given it in HSLABS_ACCOUNT or HSLABS_ACCOUNT_FILE in place of the folder. The text is the account's password: keep
// it out of logs. Not while a client is open.
func ExportAccount(state string) (string, error) {
	cs := C.CString(state)
	defer C.free(unsafe.Pointer(cs))
	var login, why [512]C.char
	var r C.int
	run(func() { r = C.hslabs_export_account(cs, &login[0], C.int(len(login)), &why[0], C.int(len(why))) })
	if r != 0 {
		return "", errors.New("hslabs: " + C.GoString(&why[0]))
	}
	return C.GoString(&login[0]), nil
}

// StartupKeyFingerprint gives the fingerprint of the client's startup encryption, the AES key and IV every connection
// uses until the server's session key: the first 12 hex digits of SHA-256 over the key then the IV, to tell builds'
// keys apart. The SDK never gives out the key itself. It starts the runtime from HSLABS_GAME as Open does.
func StartupKeyFingerprint() (string, error) {
	var out, why [512]C.char
	var r C.int
	run(func() { r = C.hslabs_startup_key_fingerprint(&out[0], C.int(len(out)), &why[0], C.int(len(why))) })
	if r != 0 {
		return "", errors.New("hslabs: " + C.GoString(&why[0]))
	}
	return C.GoString(&out[0]), nil
}

// HoldsStartupKey reports whether data holds the client's startup key or IV, raw, in hex (either case) or in base64,
// so a program can keep them out of what it publishes. It starts the runtime from HSLABS_GAME as Open does.
func HoldsStartupKey(data []byte) (bool, error) {
	var why [512]C.char
	var r C.int
	run(func() {
		r = C.hslabs_holds_startup_key(unsafe.Pointer(unsafe.SliceData(data)), C.size_t(len(data)), &why[0], C.int(len(why)))
	})
	if r < 0 {
		return false, errors.New("hslabs: " + C.GoString(&why[0]))
	}
	return r == 1, nil
}

// CreateAccount makes a new account, as the game starts a new game, and writes its login to <state>/login.info. It
// blocks until made, failed or ctx is done. Not while a client is open.
func CreateAccount(ctx context.Context, state string) error {
	cs := C.CString(state)
	defer C.free(unsafe.Pointer(cs))
	return accountCall(ctx, func(stop *[0]byte, buf *C.char, size C.int) C.int {
		return C.hslabs_create_account(cs, stop, nil, buf, size)
	})
}

// SignInWithSteamTicket signs in to the account bound to a Steam account, as the game's Steam build logs in, and
// writes its login to <state>/login.info. ticket is a login ticket Steam gave Hades Star for that account
// (ISteamUser::GetAuthSessionTicket, as the game asks for one: 1 to 1024 bytes), taken while it is still valid. It
// never makes an account, and blocks until signed in, refused or ctx is done. Not while a client is open. Keep the
// ticket out of logs.
func SignInWithSteamTicket(ctx context.Context, state string, ticket []byte) error {
	if len(ticket) == 0 {
		return errors.New("hslabs: a Steam login ticket holds 1 to 1024 bytes")
	}
	cs := C.CString(state)
	defer C.free(unsafe.Pointer(cs))
	ct := C.CBytes(ticket)
	defer C.free(ct)
	return accountCall(ctx, func(stop *[0]byte, buf *C.char, size C.int) C.int {
		return C.hslabs_sign_in_with_steam_ticket(cs, ct, C.size_t(len(ticket)), stop, nil, buf, size)
	})
}
