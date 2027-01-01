package gomix

import "time"

// SocketOption says how a socket is kept: SocketOrigins, SocketReadLimit
// and SocketPingEvery.
type SocketOption func(settings *socketSettings)

// socketSettings are what a socket's options set.
type socketSettings struct {
	origins   []string
	readLimit int64
	pingEvery time.Duration
}

// The settings of a socket that is given no options.
const (
	// socketReadLimit is the largest message a socket reads: 32 KiB.
	socketReadLimit = 32 << 10
	// socketPingEvery is how often a socket asks the browser whether it
	// is still there, so a connection that died quietly is closed.
	socketPingEvery = 30 * time.Second
	// socketOutbox is how many published messages wait for a socket to
	// send them before it is closed for reading too slowly.
	socketOutbox = 64
	// socketWriteTimeout is how long a message may take to send.
	socketWriteTimeout = 10 * time.Second
)

func defaultSocketSettings() socketSettings {
	return socketSettings{readLimit: socketReadLimit, pingEvery: socketPingEvery}
}

// SocketOrigins lets pages of other sites open the socket: each pattern
// matches a host, such as "app.example.com" or "*.example.com". Without
// it, only pages of the socket's own host may, so another site cannot
// open a socket with a visitor's cookies.
func SocketOrigins(patterns ...string) SocketOption {
	return func(settings *socketSettings) {
		settings.origins = append(settings.origins, patterns...)
	}
}

// SocketReadLimit is the largest message the socket reads, in bytes; a
// larger one closes it with CloseMessageTooBig. Left out, it is 32 KiB.
func SocketReadLimit(bytes int64) SocketOption {
	return func(settings *socketSettings) {
		settings.readLimit = bytes
	}
}

// SocketPingEvery is how often the socket pings the browser, closing it
// when no answer comes in that time; zero never pings. Left out, it is
// every 30 seconds.
func SocketPingEvery(interval time.Duration) SocketOption {
	return func(settings *socketSettings) {
		settings.pingEvery = interval
	}
}
