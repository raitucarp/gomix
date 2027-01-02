package gomix

import (
	"net/http"
	"sync"
)

// CSRFTokenField names the hidden field that carries a form's token, which
// CSRFProtection adds to every form that posts.
const CSRFTokenField = "gomix-csrf-token"

// HeaderCSRFToken carries the token of a request a script sends, such as
// htmx, which every page under CSRFProtection tells to send it.
const HeaderCSRFToken HeaderName = "X-Csrf-Token"

// csrfSettings are what CSRFProtection is told, and the routes that opt
// out of its check.
type csrfSettings struct {
	cookie *ResponseCookie
	// exempt are the paths whose requests are not checked.
	exempt []LocationPath
	// exemptRoutes routes the exempt paths, in every language, built on
	// the first request.
	building     sync.Once
	exemptRoutes *http.ServeMux
}

// CSRFOption changes how CSRFProtection works.
type CSRFOption func(settings *csrfSettings)

// CSRFProtection turns away requests another site makes a visitor's
// browser send: cross-site request forgery. Every form that posts gets a
// hidden CSRFTokenField, every page tells htmx to send the token in
// HeaderCSRFToken, and a request that changes something (any method but
// GET, HEAD, OPTIONS and TRACE) sent as a form or as text, as another
// site's page can, is answered with StatusForbidden unless it carries the
// token. Requests sent as JSON or another type need the browser to ask
// first, so another site cannot send them, and pass. Handlers write no
// code for any of it.
//
//	App(CSRFProtection(), Web(...), RestAPI(...))
//
// A route that takes posts from other sites, such as a payment provider's
// notice, opts out with PageSkipsCSRFCheck, FragmentSkipsCSRFCheck,
// OperationSkipsCSRFCheck or CSRFExemptPaths.
func CSRFProtection(options ...CSRFOption) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return AppScope, func(...any) {
			settings := &csrfSettings{cookie: Cookie("gomix-csrf").HttpOnly().SameSiteLax()}
			for _, option := range options {
				option(settings)
			}
			app.addLayer(layerForgeryProtection, csrfLayer(app, settings))
		}
	}
}

// CSRFCookie is the cookie the visitor's secret goes in, which tokens are
// checked against: its name and attributes. The default is
// Cookie("gomix-csrf").HttpOnly().SameSiteLax(), made Secure on HTTPS.
func CSRFCookie(cookie *ResponseCookie) CSRFOption {
	return func(settings *csrfSettings) { settings.cookie = cookie }
}

// CSRFExemptPaths leaves the requests at paths unchecked: routes other
// sites post to on purpose, such as a webhook. Paths are route patterns,
// such as /hooks/{provider}.
func CSRFExemptPaths(paths ...LocationPath) CSRFOption {
	return func(settings *csrfSettings) { settings.exempt = append(settings.exempt, paths...) }
}

// PageSkipsCSRFCheck leaves the page's requests unchecked by
// CSRFProtection. Give it to PageAt.
func PageSkipsCSRFCheck() AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return PageScope, func(params ...any) {
			if page, ok := pageOf(params); ok {
				app.skipCSRFCheck(page.path)
			}
		}
	}
}

// FragmentSkipsCSRFCheck leaves the fragment's requests unchecked by
// CSRFProtection. Give it to FragmentAt.
func FragmentSkipsCSRFCheck() AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return FragmentScope, func(params ...any) {
			if len(params) == 0 {
				return
			}
			if fragment, ok := params[0].(*Fragment); ok {
				app.skipCSRFCheck(LocationPath(fragment.path))
			}
		}
	}
}

// OperationSkipsCSRFCheck leaves the operation's requests unchecked by
// CSRFProtection: one other sites call with a form on purpose.
func OperationSkipsCSRFCheck() OperationOption {
	return func(operation *operation) { operation.skipsCSRFCheck = true }
}

// skipCSRFCheck exempts path, whether CSRFProtection comes before or
// after the route is declared.
func (app *Application) skipCSRFCheck(path LocationPath) {
	app.csrfExempt = append(app.csrfExempt, path)
}
