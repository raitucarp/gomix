package gomix

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"net/http"
	"sync"
)

// csrfSecretSize is the bytes of a visitor's secret, and of each token's
// mask.
const csrfSecretSize = 32

// csrfVisitor is one request's view of its visitor's secret: the one its
// cookie holds, or one made for it, which then goes out in a cookie.
type csrfVisitor struct {
	mutex  sync.Mutex
	secret []byte
	// fresh is whether the secret was made for this request, so the
	// response sets the cookie; issued is whether a token was handed out.
	fresh, issued bool
}

// csrfKey keeps a request's visitor in its context.
type csrfKey struct{}

// newCSRFVisitor reads the secret from the request's cookie called name,
// or makes one.
func newCSRFVisitor(request *http.Request, name string) *csrfVisitor {
	if cookie, err := request.Cookie(name); err == nil {
		if secret, err := base64.RawURLEncoding.DecodeString(cookie.Value); err == nil && len(secret) == csrfSecretSize {
			return &csrfVisitor{secret: secret}
		}
	}
	secret := make([]byte, csrfSecretSize)
	rand.Read(secret)
	return &csrfVisitor{secret: secret, fresh: true}
}

// token is a new token for the visitor: the secret hidden under a random
// mask, so no two pages carry the same token and a compressed page gives
// the secret away to no one.
func (visitor *csrfVisitor) token() string {
	visitor.mutex.Lock()
	visitor.issued = true
	visitor.mutex.Unlock()
	masked := make([]byte, 2*csrfSecretSize)
	rand.Read(masked[:csrfSecretSize])
	for index := range csrfSecretSize {
		masked[csrfSecretSize+index] = masked[index] ^ visitor.secret[index]
	}
	return base64.RawURLEncoding.EncodeToString(masked)
}

// accepts is whether token was made from the visitor's secret.
func (visitor *csrfVisitor) accepts(token string) bool {
	if visitor.fresh {
		return false
	}
	masked, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil || len(masked) != 2*csrfSecretSize {
		return false
	}
	unmasked := make([]byte, csrfSecretSize)
	for index := range csrfSecretSize {
		unmasked[index] = masked[index] ^ masked[csrfSecretSize+index]
	}
	return subtle.ConstantTimeCompare(unmasked, visitor.secret) == 1
}

// needsCookie is whether the response must set the visitor's cookie: a
// token was handed out from a secret the browser does not hold yet.
func (visitor *csrfVisitor) needsCookie() bool {
	visitor.mutex.Lock()
	defer visitor.mutex.Unlock()
	return visitor.fresh && visitor.issued
}

// cookieValue is the secret as the cookie holds it.
func (visitor *csrfVisitor) cookieValue() string {
	return base64.RawURLEncoding.EncodeToString(visitor.secret)
}

// CSRFTokenOf is a token for the request from answers, for a form or a
// script gomix does not write, such as one a page builds by hand: send it
// as CSRFTokenField or in HeaderCSRFToken. It is "" when the app has no
// CSRFProtection.
func CSRFTokenOf(from requested) string {
	return csrfTokenOfRequest(from.Request())
}

// csrfTokenOfRequest is a token for request, or "".
func csrfTokenOfRequest(request *http.Request) string {
	if request == nil {
		return ""
	}
	visitor, found := request.Context().Value(csrfKey{}).(*csrfVisitor)
	if !found {
		return ""
	}
	return visitor.token()
}
