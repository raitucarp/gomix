package gomix

import (
	"net/http"
	"slices"
)

// PageMiddleware passes the page, and the pages under it, through
// middleware, the first given outermost: a guard such as RequireUser, or a
// rate limit. Give it to PageAt.
//
//	PageAt("/account", PageComponent(accountPage), PageMiddleware(RequireUser(signInRoute)))
func PageMiddleware(middleware ...Middleware) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return PageScope, func(params ...any) {
			if page, ok := pageOf(params); ok {
				page.middleware = append(page.middleware, middleware...)
			}
		}
	}
}

// FragmentMiddleware passes the fragment through middleware, the first
// given outermost, as PageMiddleware does a page. Give it to FragmentAt.
func FragmentMiddleware(middleware ...Middleware) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return FragmentScope, func(params ...any) {
			if len(params) == 0 {
				return
			}
			if fragment, ok := params[0].(*Fragment); ok {
				fragment.middleware = append(fragment.middleware, middleware...)
			}
		}
	}
}

// wrapMiddleware passes handler through middleware, the first outermost.
func wrapMiddleware(middleware []Middleware, handler http.Handler) http.Handler {
	for index := len(middleware) - 1; index >= 0; index-- {
		handler = middleware[index](handler)
	}
	return handler
}

// inheritMiddleware gives a page under another the outer page's
// middleware, which runs first.
func inheritMiddleware(outer []Middleware, own []Middleware) []Middleware {
	if len(outer) == 0 {
		return own
	}
	return append(slices.Clone(outer), own...)
}
