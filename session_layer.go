package gomix

import (
	"context"
	"log"
	"net/http"
	"time"
)

// sessionLayer finds each request's session in its cookie when something
// asks for it, and saves it, setting the cookie, just before the
// response's header goes out, when it changed.
func sessionLayer(settings sessionSettings) Middleware {
	name := settings.cookie.Name()
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
			slot := &sessionSlot{load: func() *Session {
				return loadSession(request, settings.store, name)
			}}
			request = request.WithContext(context.WithValue(request.Context(), sessionKey{}, slot))
			hooked := hookResponse(writer, func() {
				if slot.loaded() {
					saveSession(writer, request, slot.session, settings)
				}
			})
			next.ServeHTTP(hooked, request)
			if response, isHooked := hooked.(*hookedResponse); isHooked {
				response.finish()
			}
		})
	}
}

// loadSession is the session the request's cookie names, or a new one.
func loadSession(request *http.Request, store SessionStore, name string) *Session {
	session := &Session{values: SessionValues{}, kept: true}
	cookie, err := request.Cookie(name)
	if err != nil || cookie.Value == "" {
		return session
	}
	values, err := store.Load(request.Context(), cookie.Value)
	if err != nil {
		log.Printf("gomix: load a session: %v", err)
		return session
	}
	if values != nil {
		session.values = values
		session.token = cookie.Value
	}
	return session
}

// saveSession keeps a session that changed and sets its cookie, or drops
// both for a destroyed one. writer is the response under the hook, so
// the cookie goes out with the header.
func saveSession(writer http.ResponseWriter, request *http.Request, session *Session, settings sessionSettings) {
	values, token, changed, renewed, destroyed := session.snapshot()
	if !changed {
		return
	}
	cookie := settings.cookie.Clone()
	if request.TLS != nil {
		cookie.Secure()
	}
	ctx := request.Context()
	if token != "" && (renewed || destroyed) {
		if err := settings.store.Delete(ctx, token); err != nil {
			log.Printf("gomix: delete a session: %v", err)
		}
		token = ""
	}
	if destroyed && len(values) == 0 {
		cookie.Expire().Write(writer)
		return
	}
	saved, err := settings.store.Save(ctx, token, values, time.Now().Add(settings.lifetime))
	if err != nil {
		log.Printf("gomix: save a session: %v", err)
		return
	}
	cookie.Value(saved).MaximumAge(settings.lifetime).Write(writer)
}
