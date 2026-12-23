package hslabs

import (
	"syscall"
	"testing"
	"time"
)

func TestRunFromAnotherGoroutineWaitsForTheGameThread(t *testing.T) {
	release := make(chan struct{})
	busy := make(chan struct{})
	go run(func() {
		close(busy)
		<-release
	})
	<-busy
	ran := make(chan int)
	go run(func() { ran <- syscall.Gettid() })
	select {
	case <-ran:
		t.Fatal("a call ran while the game thread was busy with another")
	case <-time.After(50 * time.Millisecond):
	}
	close(release)
	if tid := <-ran; int64(tid) != gameThread.Load() {
		t.Errorf("the call ran on thread %d, not the game thread %d", tid, gameThread.Load())
	}
}

func TestRunFromTheGameThreadRunsAtOnce(t *testing.T) {
	inner := false
	run(func() { run(func() { inner = true }) })
	if !inner {
		t.Error("a call from the game thread did not run")
	}
}
