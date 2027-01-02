package gomix

import (
	"crypto/rand"
	"log"
	"time"
)

// sessionSettings are what Sessions is told.
type sessionSettings struct {
	store     SessionStore
	secrets   [][]byte
	encrypted bool
	cookie    *ResponseCookie
	lifetime  time.Duration
}

// SessionOption changes how Sessions keeps sessions.
type SessionOption func(settings *sessionSettings)

// defaultSessionLifetime is how long a session lasts unless
// SessionLifetime says otherwise: two weeks.
const defaultSessionLifetime = 14 * 24 * time.Hour

// Sessions keeps a session for each visitor, which SessionOf and
// SessionKey read and change: in a sealed cookie unless SessionStoredIn
// names another store.
//
//	App(
//		Sessions(SessionSecrets(secret)),
//		Web(...),
//	)
//
// Give the cookie store secrets that stay the same across restarts, read
// from the environment or a secret store: without any, a new one is made
// each time the server starts, and every session ends with it.
func Sessions(options ...SessionOption) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return AppScope, func(...any) {
			settings := sessionSettings{
				cookie:   Cookie("gomix-session").HttpOnly().SameSiteLax(),
				lifetime: defaultSessionLifetime,
			}
			for _, option := range options {
				option(&settings)
			}
			if settings.store == nil {
				settings.store = defaultCookieStore(settings)
			}
			app.addLayer(layerSessions, sessionLayer(settings))
		}
	}
}

// defaultCookieStore is the cookie store with the secrets given, or with
// a secret made now when none is.
func defaultCookieStore(settings sessionSettings) SessionStore {
	secrets := settings.secrets
	if len(secrets) == 0 {
		log.Println("gomix: Sessions has no SessionSecrets, so sessions end whenever the server restarts.")
		secret := make([]byte, shortestSecret)
		rand.Read(secret)
		secrets = [][]byte{secret}
	}
	store := NewCookieSessionStore(secrets...)
	if settings.encrypted {
		store.Encrypted()
	}
	return store
}

// SessionSecrets seals the cookies sessions are kept in with secrets, each
// 32 random bytes or more: the first seals, and any opens, so put a new
// secret first and keep the old one until its sessions have expired.
func SessionSecrets(secrets ...[]byte) SessionOption {
	return func(settings *sessionSettings) { settings.secrets = append(settings.secrets, secrets...) }
}

// SessionEncrypted encrypts the cookies sessions are kept in, so the
// browser cannot read them either.
func SessionEncrypted() SessionOption {
	return func(settings *sessionSettings) { settings.encrypted = true }
}

// SessionStoredIn keeps sessions in store in place of sealed cookies; the
// cookie then holds the session's token alone.
func SessionStoredIn(store SessionStore) SessionOption {
	return func(settings *sessionSettings) { settings.store = store }
}

// SessionCookie is the cookie the session's token goes in: its name and
// attributes. The default is Cookie("gomix-session").HttpOnly().SameSiteLax(),
// made Secure on HTTPS requests; its lifetime is SessionLifetime's.
func SessionCookie(cookie *ResponseCookie) SessionOption {
	return func(settings *sessionSettings) { settings.cookie = cookie }
}

// SessionLifetime is how long a session lasts from the last time it
// changed: two weeks unless set.
func SessionLifetime(lifetime time.Duration) SessionOption {
	return func(settings *sessionSettings) { settings.lifetime = lifetime }
}
