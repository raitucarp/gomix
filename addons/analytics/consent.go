package analytics

import "net/http"

// Consent is the visitor's answer to the consent banner.
type Consent string

// The answers a visitor may have given.
const (
	// ConsentUnasked is no answer yet, or one older than ConsentLifetime.
	ConsentUnasked Consent = ""
	// ConsentGranted lets providers that wait for consent load.
	ConsentGranted Consent = "granted"
	// ConsentDenied keeps them from loading.
	ConsentDenied Consent = "denied"
)

// ConsentCookie is the first-party cookie the visitor's answer is kept in,
// on the site's own domain, so the server can read it too. It holds the
// answer alone.
const ConsentCookie = "gomix-analytics-consent"

// ConsentLifetime is how long an answer is kept, in days, before the
// banner asks again: six months, as the French regulator, the CNIL,
// recommends.
const ConsentLifetime = 182

// ConsentOf reads the answer a request's visitor gave, such as to write a
// page whose content depends on it.
func ConsentOf(request *http.Request) Consent {
	cookie, err := request.Cookie(ConsentCookie)
	if err != nil {
		return ConsentUnasked
	}
	switch Consent(cookie.Value) {
	case ConsentGranted:
		return ConsentGranted
	case ConsentDenied:
		return ConsentDenied
	}
	return ConsentUnasked
}
