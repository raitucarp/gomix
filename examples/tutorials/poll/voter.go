package poll

import (
	"net/http"
	"time"
)

// The voted cookie marks a browser that has voted, so that sending the
// ballot again, or reloading the results it was sent to, counts nothing.
const (
	votedCookie = "voted"
	votedValue  = "true"
	voteLasts   = 30 * 24 * time.Hour
)

// hasVoted reports whether the browser that sent request has voted.
func hasVoted(request *http.Request) bool {
	cookie, err := request.Cookie(votedCookie)
	return err == nil && cookie.Value == votedValue
}

// rememberVoter tells the browser to send the voted cookie from now on.
// HttpOnly keeps it from scripts; SameSite keeps other sites from voting
// in the reader's name.
func rememberVoter(response http.ResponseWriter) {
	http.SetCookie(response, &http.Cookie{
		Name:     votedCookie,
		Value:    votedValue,
		Path:     "/",
		MaxAge:   int(voteLasts.Seconds()),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
}
