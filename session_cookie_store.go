package gomix

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

// CookieSessionStore keeps each session in the browser's cookie itself,
// sealed: signed, so the browser cannot change it, and, when Encrypted,
// unreadable too. The server keeps nothing, so any number of servers read
// the same sessions; a cookie holds 4 KB at most, so keep the values
// small, such as the user's identifier rather than the user. It is the
// store Sessions uses unless SessionStoredIn names another.
type CookieSessionStore struct {
	secrets [][]byte
	sealing *sealer
	now     func() time.Time
}

// sealedSession is a session as its cookie holds it.
type sealedSession struct {
	Values  SessionValues `json:"v"`
	Expires int64         `json:"e"`
}

// largestCookie is the most a session cookie may hold: browsers take 4096
// bytes with the name and attributes.
const largestCookie = 3800

// sessionPurpose keeps the sessions' seals apart from the forgery
// tokens'.
const sessionPurpose = "session"

// NewCookieSessionStore is a store that seals sessions with secrets, each
// 32 random bytes or more: the first seals, and any opens, so a secret is
// replaced by putting the new one first. It panics on a short secret,
// which is a mistake in the program.
func NewCookieSessionStore(secrets ...[]byte) *CookieSessionStore {
	sealing, err := newSealer(sessionPurpose, secrets, false)
	if err != nil {
		panic(err)
	}
	return &CookieSessionStore{secrets: secrets, sealing: sealing, now: time.Now}
}

// Encrypted encrypts the sessions too, so the browser cannot read what is
// in them, not only not change it.
func (store *CookieSessionStore) Encrypted() *CookieSessionStore {
	sealing, err := newSealer(sessionPurpose, store.secrets, true)
	if err != nil {
		panic(err)
	}
	store.sealing = sealing
	return store
}

// Load opens the session token holds, or nil when it was not sealed by
// this store or has expired.
func (store *CookieSessionStore) Load(ctx context.Context, token string) (SessionValues, error) {
	payload, err := store.sealing.open(sessionPurpose, token)
	if err != nil {
		return nil, nil
	}
	var sealed sealedSession
	if err := json.Unmarshal(payload, &sealed); err != nil {
		return nil, nil
	}
	if !store.now().Before(time.Unix(sealed.Expires, 0)) {
		return nil, nil
	}
	return sealed.Values, nil
}

// Save seals values with when they expire into the token the cookie
// holds.
func (store *CookieSessionStore) Save(ctx context.Context, token string, values SessionValues, expires time.Time) (string, error) {
	payload, err := json.Marshal(sealedSession{Values: values, Expires: expires.Unix()})
	if err != nil {
		return "", err
	}
	sealed := store.sealing.seal(sessionPurpose, payload)
	if len(sealed) > largestCookie {
		return "", fmt.Errorf("gomix: the session takes %d bytes, more than a cookie holds; keep less in it, or keep sessions in a store on the server", len(sealed))
	}
	return sealed, nil
}

// Delete does nothing: the browser drops the cookie, and the server kept
// nothing.
func (store *CookieSessionStore) Delete(ctx context.Context, token string) error {
	return nil
}
