package gomix

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"
)

// Session is what the app remembers of one visitor between requests, kept
// by the store Sessions names and found again through a cookie. Read and
// change it through SessionKey, which types each value; a page, fragment,
// API request, socket or stream finds its session with SessionOf.
//
// A changed session is saved as the response's header goes out, so change
// it before the page writes anything. A Session may be used from any
// goroutine.
type Session struct {
	mutex  sync.Mutex
	values SessionValues
	// token is what the cookie held when the session was loaded, "" for a
	// new one.
	token string
	// changed, renewed and destroyed say what saving does.
	changed, renewed, destroyed bool
	// kept is whether the app keeps sessions at all: a session of an app
	// without Sessions is never saved.
	kept bool
}

// SessionValues are a session's values, each written as JSON, by the name
// of its SessionKey: what a SessionStore keeps.
type SessionValues map[string]json.RawMessage

// sessionKey keeps a request's session in its context.
type sessionKey struct{}

// sessionSlot loads a request's session the first time it is asked for,
// so a request for a file never touches the store.
type sessionSlot struct {
	once    sync.Once
	load    func() *Session
	session *Session
}

// get is the request's session, loaded once.
func (slot *sessionSlot) get() *Session {
	slot.once.Do(func() { slot.session = slot.load() })
	return slot.session
}

// loaded is whether anything asked for the session, so it may have
// changed.
func (slot *sessionSlot) loaded() bool {
	return slot.session != nil
}

// warnedNoSessions makes SessionOf say once that the app keeps no
// sessions.
var warnedNoSessions sync.Once

// SessionOf is the session of the request from answers: a page, fragment,
// API request, socket or stream. An app without Sessions has none to keep,
// so its sessions are empty and forget what is put in them, and the log
// says so once.
func SessionOf(from requested) *Session {
	return sessionOfRequest(from.Request())
}

// sessionOfRequest is request's session.
func sessionOfRequest(request *http.Request) *Session {
	if request != nil {
		if slot, found := request.Context().Value(sessionKey{}).(*sessionSlot); found {
			return slot.get()
		}
	}
	warnedNoSessions.Do(func() {
		log.Println("gomix: a session was asked for, but the app keeps none: add Sessions() to App.")
	})
	return &Session{values: SessionValues{}}
}

// Renew gives the session a new token and keeps its values, so a token
// someone else saw before no longer reaches it. Renew it when the visitor
// signs in, as SignIn does.
func (session *Session) Renew() {
	session.mutex.Lock()
	defer session.mutex.Unlock()
	session.renewed = true
	session.changed = true
}

// Destroy forgets the session and everything in it, and tells the
// browser to drop its cookie, as SignOut does.
func (session *Session) Destroy() {
	session.mutex.Lock()
	defer session.mutex.Unlock()
	session.values = SessionValues{}
	session.destroyed = true
	session.changed = true
}

// Kept is whether the session is saved between requests: false when the
// app has no Sessions.
func (session *Session) Kept() bool {
	return session.kept
}

// raw is the value kept under name, and whether there is one.
func (session *Session) raw(name string) (json.RawMessage, bool) {
	session.mutex.Lock()
	defer session.mutex.Unlock()
	value, found := session.values[name]
	return value, found
}

// put keeps value under name.
func (session *Session) put(name string, value json.RawMessage) {
	session.mutex.Lock()
	defer session.mutex.Unlock()
	session.values[name] = value
	session.changed = true
}

// remove forgets the value under name, and tells whether there was one.
func (session *Session) remove(name string) (json.RawMessage, bool) {
	session.mutex.Lock()
	defer session.mutex.Unlock()
	value, found := session.values[name]
	if found {
		delete(session.values, name)
		session.changed = true
	}
	return value, found
}

// snapshot is what saving the session needs, read under its lock.
func (session *Session) snapshot() (values SessionValues, token string, changed, renewed, destroyed bool) {
	session.mutex.Lock()
	defer session.mutex.Unlock()
	values = make(SessionValues, len(session.values))
	for name, value := range session.values {
		values[name] = value
	}
	return values, session.token, session.changed, session.renewed, session.destroyed
}
