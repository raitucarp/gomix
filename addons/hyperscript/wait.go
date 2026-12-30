package hyperscript

import (
	"strings"
	"time"
)

// Wait waits for duration before the next command.
func Wait(duration time.Duration) Command { return command("wait " + Duration(duration).source) }

// WaitFor waits until one of handlers' events happens; the event is then
// It, and Listener.Taking reads its properties.
func WaitFor(handlers ...Handler) *WaitCommand { return &WaitCommand{handlers: handlers} }

// WaitCommand waits for an event.
type WaitCommand struct {
	handlers []Handler
	timeout  time.Duration
}

// OrTimeout stops waiting after duration, if no event came.
func (wait *WaitCommand) OrTimeout(duration time.Duration) *WaitCommand {
	wait.timeout = duration
	return wait
}

// HyperscriptCommand is the hyperscript that waits.
func (wait *WaitCommand) HyperscriptCommand() string {
	written := make([]string, 0, len(wait.handlers)+1)
	for _, handler := range wait.handlers {
		written = append(written, handler.HyperscriptHandler())
	}
	if wait.timeout > 0 {
		written = append(written, Duration(wait.timeout).source)
	}
	return "wait for " + strings.Join(written, " or ")
}

// Settle waits until the transitions and animations of target are done.
func Settle(target Expression) Command { return command("settle " + operand(target)) }
