package gomix

import (
	"context"
	"time"
)

// SessionStore keeps sessions between requests. The browser holds a token
// in a cookie and the store finds the session by it: a token that is the
// session itself, sealed, for a CookieSessionStore, the default; a random
// name for a MemorySessionStore, or for a store of your own over a
// database or a cache shared by many servers.
type SessionStore interface {
	// Load is the session token names, or nil when the store has none,
	// such as when it expired.
	Load(ctx context.Context, token string) (SessionValues, error)
	// Save keeps values until expires, and answers the token the browser
	// holds from now on: token, when it is the store's, or a new one for
	// an empty token or one the store did not give.
	Save(ctx context.Context, token string, values SessionValues, expires time.Time) (string, error)
	// Delete forgets the session token names.
	Delete(ctx context.Context, token string) error
}
