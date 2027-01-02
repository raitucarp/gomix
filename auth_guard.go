package gomix

import (
	"net/http"
	"net/url"
)

// NextQuery is the query parameter RequireUser gives the sign-in page: the
// address the visitor asked for, to go back to once signed in.
const NextQuery = "next"

// RequireUser lets through the requests of a signed-in visitor, and turns
// away anyone else: a browser loading a page is sent to signIn, with the
// address it asked for in NextQuery, and an API or htmx request is
// answered with StatusUnauthorized. Give it to PageMiddleware,
// FragmentMiddleware or UseMiddleware. Needs Sessions.
//
//	PageAt("/account", PageComponent(accountPage), PageMiddleware(RequireUser("/sign-in")))
func RequireUser(signIn string) Middleware {
	return RequireUserWhere(nil, signIn)
}

// RequireUserWhere lets through the requests of a signed-in visitor that
// allowed accepts, such as a user who is staff, as RequireUser does
// anyone signed in; a signed-in visitor allowed refuses is answered with
// StatusForbidden.
//
//	UseMiddleware(RequireUserWhere(staff.Includes, "/sign-in"))
func RequireUserWhere(allowed func(user UserID) bool, signIn string) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
			user, signedIn := SignedInUser(heldRequest{request})
			switch {
			case !signedIn && isPageRequest(request):
				http.Redirect(writer, request, signInAddress(signIn, request), http.StatusSeeOther)
			case !signedIn:
				Unauthorized("Sign in first.").ServeHTTP(writer, request)
			case allowed != nil && !allowed(user):
				Forbidden("This account may not do this.").ServeHTTP(writer, request)
			default:
				next.ServeHTTP(writer, request)
			}
		})
	}
}

// signInAddress is signIn with the address request asked for as its
// NextQuery, for the sign-in page to send the visitor back to.
func signInAddress(signIn string, request *http.Request) string {
	address, err := url.Parse(signIn)
	if err != nil {
		return signIn
	}
	query := address.Query()
	query.Set(NextQuery, request.URL.RequestURI())
	address.RawQuery = query.Encode()
	return address.String()
}

// NextAddress is where a sign-in page sends the visitor once signed in:
// the address RequireUser kept in NextQuery when it is one of the site's
// own, or fallback. An address of another site is never followed, so a
// link cannot use the sign-in page to send visitors elsewhere.
func NextAddress(from requested, fallback string) string {
	next := from.Request().URL.Query().Get(NextQuery)
	if next == "" {
		next = from.Request().FormValue(NextQuery)
	}
	parsed, err := url.Parse(next)
	if next == "" || err != nil || parsed.IsAbs() || parsed.Host != "" || len(next) < 1 || next[0] != '/' || (len(next) > 1 && (next[1] == '/' || next[1] == '\\')) {
		return fallback
	}
	return next
}
