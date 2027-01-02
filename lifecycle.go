package gomix

import (
	"context"
	"sync"
	"sync/atomic"
	"time"
)

// LifecycleHook runs when the server starts or stops, given a context
// that ends at the hook's deadline.
type LifecycleHook func(ctx context.Context) error

// lifecycle is what the app does as its server starts and stops: the
// hooks it runs, the connections it keeps open, and whether it is
// stopping.
type lifecycle struct {
	starting []LifecycleHook
	stopping []LifecycleHook
	// services run while the server does, such as the job runner: they
	// start after the starting hooks and stop before the stopping ones.
	services []lifecycleService
	// timeout is how long stopping may take, and drainDelay how long the
	// app says it is not ready before it stops taking requests.
	timeout    time.Duration
	drainDelay time.Duration

	// draining is whether readiness says no: the app is stopping.
	draining atomic.Bool
	// closing ends when the app stops, which closes the sockets and
	// streams still open.
	closing context.Context
	close   context.CancelFunc

	mutex sync.Mutex
	// live counts the sockets and streams open; idle is closed when the
	// count falls to none while someone waits for it.
	live   int
	idle   chan struct{}
	closed bool
}

// lifecycleService is work that runs while the server does.
type lifecycleService interface {
	start(ctx context.Context) error
	// stop ends the work, waiting for what is under way until deadline;
	// it does nothing when the service has not started.
	stop(deadline context.Context) error
}

// defaultShutdownTimeout is how long stopping may take unless
// ShutdownTimeout says otherwise.
const defaultShutdownTimeout = 30 * time.Second

// newLifecycle is the lifecycle of an app not yet started.
func newLifecycle() *lifecycle {
	closing, close := context.WithCancel(context.Background())
	return &lifecycle{timeout: defaultShutdownTimeout, closing: closing, close: close}
}

// enter counts a socket or stream that opens, and gives what to call
// once it ends; false once the app is stopping, when none may open.
func (life *lifecycle) enter() (leave func(), entered bool) {
	life.mutex.Lock()
	defer life.mutex.Unlock()
	if life.closed {
		return nil, false
	}
	life.live++
	var once sync.Once
	return func() {
		once.Do(func() {
			life.mutex.Lock()
			defer life.mutex.Unlock()
			life.live--
			if life.live == 0 && life.idle != nil {
				close(life.idle)
				life.idle = nil
			}
		})
	}, true
}

// closeLive stops new sockets and streams, and tells the open ones to
// end: a socket closes with CloseServiceRestart, which htmx answers by
// connecting again, to another server or to this one restarted.
func (life *lifecycle) closeLive() {
	life.mutex.Lock()
	life.closed = true
	life.mutex.Unlock()
	life.close()
}

// waitLive waits until every socket and stream has ended, or ctx does.
func (life *lifecycle) waitLive(ctx context.Context) error {
	life.mutex.Lock()
	if life.live == 0 {
		life.mutex.Unlock()
		return nil
	}
	if life.idle == nil {
		life.idle = make(chan struct{})
	}
	idle := life.idle
	life.mutex.Unlock()
	select {
	case <-idle:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// liveCount is how many sockets and streams are open.
func (life *lifecycle) liveCount() int {
	life.mutex.Lock()
	defer life.mutex.Unlock()
	return life.live
}
