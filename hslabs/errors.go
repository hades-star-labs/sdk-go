package hslabs

// #include <hslabs.h>
import "C"

import (
	"errors"
	"fmt"
)

// The errors a call returns. Test for them with errors.Is, and for a refusal with errors.As and *RefusedError.
var (
	// ErrNoStar: the client is in no star, or not logged in.
	ErrNoStar = errors.New("hslabs: the client is in no star")
	// ErrNotFound: no such ship, object or design in the star the client is in.
	ErrNotFound = errors.New("hslabs: not found")
	// ErrNotSent: the game's checks took the order, then the send gate refused it.
	ErrNotSent = errors.New("hslabs: not sent")
	// ErrNoAccount: the state folder holds no account and the environment gives none.
	ErrNoAccount = errors.New("hslabs: no account")
	// ErrClosed: the client was closed.
	ErrClosed = errors.New("hslabs: the client is closed")
)

// RefusedError is the game refusing an order, as the game's UI would.
type RefusedError struct {
	Reason   string // why, in the game's words when it has them
	ReasonID string // the game's text id for the refusal (TID_...), or empty
}

// Error gives the refusal with the game's reason.
func (e *RefusedError) Error() string { return "hslabs: refused: " + e.Reason }

// result is what the C API says became of a call.
type result int

const (
	resultOK       result = C.HSLABS_OK // planned, or a view read
	resultSent     result = C.HSLABS_SENT
	resultRefused  result = C.HSLABS_REFUSED
	resultNotSent  result = C.HSLABS_NOT_SENT
	resultNotFound result = C.HSLABS_NOT_FOUND
	resultNoStar   result = C.HSLABS_NO_STAR
	resultFailed   result = C.HSLABS_FAILED
)

// errorOf is the error for a result: nil when the call was planned, read or sent.
func errorOf(r result, reason, reasonID string) error {
	switch r {
	case resultOK, resultSent:
		return nil
	case resultRefused:
		return &RefusedError{Reason: reason, ReasonID: reasonID}
	case resultNotSent:
		return wrap(ErrNotSent, reason)
	case resultNotFound:
		return wrap(ErrNotFound, reason)
	case resultNoStar:
		return wrap(ErrNoStar, reason)
	case resultFailed:
		return errors.New("hslabs: " + reason)
	default:
		return fmt.Errorf("hslabs: result %d: %s", int(r), reason)
	}
}

func wrap(err error, reason string) error {
	if reason == "" {
		return err
	}
	return fmt.Errorf("%w: %s", err, reason)
}

func cbool(b bool) C.int {
	if b {
		return 1
	}
	return 0
}
