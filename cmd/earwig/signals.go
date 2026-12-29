package main

import (
	"os"
	"os/exec"
	"os/signal"
	"sync"
	"syscall"
)

// forwarder passes a request to stop earwig on to go test, so that earwig can
// still print what ran so far.
type forwarder struct {
	mu sync.Mutex
	// target is the running process. It is nil before the process starts
	// and after it has been waited for: by then its id may belong to
	// another process.
	target  *exec.Cmd
	signals chan os.Signal
	done    chan struct{}
}

// forwardSignals starts to catch the signals that stop earwig.
func forwardSignals() *forwarder {
	f := &forwarder{signals: make(chan os.Signal, 1), done: make(chan struct{})}
	signal.Notify(f.signals, os.Interrupt, syscall.SIGTERM)
	go f.listen()

	return f
}

// to sets the started process that receives the signals, or nil for none.
func (f *forwarder) to(cmd *exec.Cmd) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.target = cmd
}

func (f *forwarder) stop() {
	signal.Stop(f.signals)
	close(f.done)
}

// listen interrupts the process on the first signal and kills it on a later
// one, for tests that ignore the interrupt.
func (f *forwarder) listen() {
	for asked := 1; ; asked++ {
		select {
		case <-f.signals:
			f.mu.Lock()
			switch {
			case f.target == nil:
			case asked == 1:
				interrupt(f.target)
			default:
				kill(f.target)
			}
			f.mu.Unlock()
		case <-f.done:
			return
		}
	}
}
