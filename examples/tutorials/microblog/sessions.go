package microblog

import (
	"crypto/rand"
	"encoding/base64"
	"net/http"
	"sync"
)

// sessionCookie is the name of the cookie that holds a session's token.
const sessionCookie = "session"

// Sessions remember who is signed in: a random token for each session,
// which the browser sends back in a cookie, and the handle it belongs to.
type Sessions struct {
	mutex   sync.Mutex
	handles map[string]string
}

// NewSessions is a store with no one signed in.
func NewSessions() *Sessions {
	return &Sessions{handles: map[string]string{}}
}

// Start signs the handle in: it makes a token too long to guess and
// sets it in a cookie that scripts cannot read (HttpOnly) and that other
// sites cannot send with their forms (SameSite Lax).
func (sessions *Sessions) Start(response http.ResponseWriter, handle string) {
	random := make([]byte, 32)
	rand.Read(random)
	token := base64.RawURLEncoding.EncodeToString(random)
	sessions.mutex.Lock()
	sessions.handles[token] = handle
	sessions.mutex.Unlock()
	http.SetCookie(response, &http.Cookie{Name: sessionCookie, Value: token, Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode})
}

// Reader is the handle of whoever sent the request, or "" for someone
// not signed in.
func (sessions *Sessions) Reader(request *http.Request) string {
	cookie, err := request.Cookie(sessionCookie)
	if err != nil {
		return ""
	}
	sessions.mutex.Lock()
	defer sessions.mutex.Unlock()
	return sessions.handles[cookie.Value]
}

// End signs the request's session out: the token is forgotten, so even a
// copy of the cookie no longer works, and the browser is told to drop it.
func (sessions *Sessions) End(response http.ResponseWriter, request *http.Request) {
	if cookie, err := request.Cookie(sessionCookie); err == nil {
		sessions.mutex.Lock()
		delete(sessions.handles, cookie.Value)
		sessions.mutex.Unlock()
	}
	http.SetCookie(response, &http.Cookie{Name: sessionCookie, Path: "/", MaxAge: -1, HttpOnly: true, SameSite: http.SameSiteLaxMode})
}
