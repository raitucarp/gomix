package gomix

import "time"

// EventStreamOption says how an event stream is kept:
// EventStreamHeartbeatEvery and EventStreamReconnectAfter.
type EventStreamOption func(settings *streamSettings)

// streamSettings are what a stream's options set.
type streamSettings struct {
	heartbeatEvery time.Duration
	reconnectAfter time.Duration
}

// streamHeartbeatEvery is how often a stream given no options writes a
// heartbeat.
const streamHeartbeatEvery = 30 * time.Second

func defaultStreamSettings() streamSettings {
	return streamSettings{heartbeatEvery: streamHeartbeatEvery}
}

// EventStreamHeartbeatEvery is how often the stream writes a comment the
// browser ignores, so a connection that died quietly is found and the
// stream ended, and proxies keep a quiet one open; zero never writes one.
// Left out, it is every 30 seconds.
func EventStreamHeartbeatEvery(interval time.Duration) EventStreamOption {
	return func(settings *streamSettings) {
		settings.heartbeatEvery = interval
	}
}

// EventStreamReconnectAfter is how long the browser waits to open the
// stream again after it ends. Left out, the browser chooses, commonly a
// few seconds.
func EventStreamReconnectAfter(delay time.Duration) EventStreamOption {
	return func(settings *streamSettings) {
		settings.reconnectAfter = delay
	}
}
