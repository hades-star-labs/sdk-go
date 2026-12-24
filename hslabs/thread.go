package hslabs

import (
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
)

// The game's runtime runs on one thread for the process's life: the thread that started it. The package keeps that
// thread in one goroutine, locked to it, from its first call, and runs every call into the SDK there; the functions
// and methods hand their work to it and wait. A call from inside a callback the SDK makes (the log, the send gate) is
// already on it and runs at once.

var (
	work       chan func()
	threadOnce sync.Once
	startOnce  sync.Once
	errStart   error
	// gameThread is the game thread's id. Its goroutine is locked to it and no other goroutine runs there, so a call
	// made on it is the game goroutine's own: from inside a piece of work, or a callback the SDK makes during one.
	gameThread atomic.Int64
)

func startThread() {
	work = make(chan func())
	ready := make(chan struct{})
	go func() {
		runtime.LockOSThread()
		gameThread.Store(int64(syscall.Gettid()))
		close(ready)
		for f := range work {
			f()
		}
	}()
	<-ready
}

// run runs f on the game thread and waits for it.
func run(f func()) {
	threadOnce.Do(startThread)
	if int64(syscall.Gettid()) == gameThread.Load() {
		f()
		return
	}
	done := make(chan struct{})
	work <- func() { f(); close(done) }
	<-done
}
