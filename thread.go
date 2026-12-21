package hslabs

import (
	"errors"
	"runtime"
	"sync"
)

// The game's runtime runs on one thread for the process's life: the thread that started it. The package keeps that
// thread in one goroutine, locked to it, and runs every call into the SDK there; the functions and methods hand their
// work to it and wait. A call from inside a callback the SDK makes (the log, the send gate) is already on it and runs
// at once.

var (
	work      chan func()
	startOnce sync.Once
	onThread  bool // set only on the game thread, while it runs a piece of work
)

// ErrNotStarted is returned by every call made before Start.
var ErrNotStarted = errors.New("hslabs: the runtime has not started (Start)")

func startThread() {
	work = make(chan func())
	go func() {
		runtime.LockOSThread()
		for f := range work {
			onThread = true
			f()
			onThread = false
		}
	}()
}

// run runs f on the game thread and waits for it.
func run(f func()) error {
	if work == nil {
		return ErrNotStarted
	}
	if onThread {
		f()
		return nil
	}
	done := make(chan struct{})
	work <- func() { f(); close(done) }
	<-done
	return nil
}
