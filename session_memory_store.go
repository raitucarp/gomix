package gomix

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"sync"
	"time"
)

// MemorySessionStore keeps sessions in the server's memory: quick, and
// gone when the server stops. It suits one server, and tests; a site on
// many servers keeps its sessions in cookies, the default, or in a store
// they share. It is safe for concurrent use.
type MemorySessionStore struct {
	mutex    sync.Mutex
	sessions map[string]memorySession
	// now is the clock, which tests move.
	now func() time.Time
	// saves counts the saves since expired sessions were last swept.
	saves int
}

// memorySession is a kept session and when it expires.
type memorySession struct {
	values  SessionValues
	expires time.Time
}

// sweepEvery is how many saves pass between sweeps of expired sessions.
const sweepEvery = 256

// NewMemorySessionStore is a store with no sessions.
func NewMemorySessionStore() *MemorySessionStore {
	return &MemorySessionStore{sessions: map[string]memorySession{}, now: time.Now}
}

// Load is the session token names, or nil when it has none or it expired.
func (store *MemorySessionStore) Load(ctx context.Context, token string) (SessionValues, error) {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	kept, found := store.sessions[token]
	if !found {
		return nil, nil
	}
	if !store.now().Before(kept.expires) {
		delete(store.sessions, token)
		return nil, nil
	}
	return copyValues(kept.values), nil
}

// Save keeps values until expires under token, or under a new random
// token when the store did not give token: a browser cannot choose the
// token of its own session.
func (store *MemorySessionStore) Save(ctx context.Context, token string, values SessionValues, expires time.Time) (string, error) {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	if _, found := store.sessions[token]; !found || token == "" {
		token = randomToken()
	}
	store.sessions[token] = memorySession{values: copyValues(values), expires: expires}
	store.saves++
	if store.saves >= sweepEvery {
		store.saves = 0
		store.sweep()
	}
	return token, nil
}

// Delete forgets the session token names.
func (store *MemorySessionStore) Delete(ctx context.Context, token string) error {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	delete(store.sessions, token)
	return nil
}

// Count is how many sessions the store keeps, expired ones included
// until they are swept.
func (store *MemorySessionStore) Count() int {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	return len(store.sessions)
}

// sweep forgets the expired sessions; the store's lock is held.
func (store *MemorySessionStore) sweep() {
	now := store.now()
	for token, kept := range store.sessions {
		if !now.Before(kept.expires) {
			delete(store.sessions, token)
		}
	}
}

// copyValues is a copy of values, so the store and a request never share
// a map.
func copyValues(values SessionValues) SessionValues {
	copied := make(SessionValues, len(values))
	for name, value := range values {
		copied[name] = value
	}
	return copied
}

// randomToken is 32 random bytes, written for a cookie: too many to
// guess.
func randomToken() string {
	random := make([]byte, 32)
	rand.Read(random)
	return base64.RawURLEncoding.EncodeToString(random)
}
