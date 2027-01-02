package gomix

import (
	"net/http"
	"time"
)

// ResponseCookie is a cookie for a response to set, built with Cookie:
//
//	Cookie("theme").Value("dark").SameSiteStrict().Secure().HttpOnly().MaximumAge(30 * 24 * time.Hour)
//
// It holds for the whole site, at path /, unless Path names another. A
// cookie that sets no lifetime lasts until the browser closes.
type ResponseCookie struct {
	cookie http.Cookie
}

// Cookie starts a cookie called name, for the whole site.
func Cookie(name string) *ResponseCookie {
	return &ResponseCookie{cookie: http.Cookie{Name: name, Path: "/"}}
}

// Name is the cookie's name.
func (cookie *ResponseCookie) Name() string {
	return cookie.cookie.Name
}

// Value is what the cookie holds.
func (cookie *ResponseCookie) Value(value string) *ResponseCookie {
	cookie.cookie.Value = value
	return cookie
}

// Path limits the cookie to the addresses under path.
func (cookie *ResponseCookie) Path(path string) *ResponseCookie {
	cookie.cookie.Path = path
	return cookie
}

// Domain shares the cookie with domain and the sites under it, such as
// example.com for shop.example.com. Left out, the cookie belongs to the
// host that set it alone.
func (cookie *ResponseCookie) Domain(domain string) *ResponseCookie {
	cookie.cookie.Domain = domain
	return cookie
}

// MaximumAge keeps the cookie for duration from now, to the second.
func (cookie *ResponseCookie) MaximumAge(duration time.Duration) *ResponseCookie {
	seconds := int(duration / time.Second)
	if seconds <= 0 {
		return cookie.Expire()
	}
	cookie.cookie.MaxAge = seconds
	return cookie
}

// ExpiresAt keeps the cookie until moment, for browsers that do not read
// MaximumAge; MaximumAge wins where both are set.
func (cookie *ResponseCookie) ExpiresAt(moment time.Time) *ResponseCookie {
	cookie.cookie.Expires = moment
	return cookie
}

// Expire tells the browser to drop the cookie now: the way to delete one.
func (cookie *ResponseCookie) Expire() *ResponseCookie {
	cookie.cookie.MaxAge = -1
	cookie.cookie.Value = ""
	return cookie
}

// Secure sends the cookie over HTTPS alone.
func (cookie *ResponseCookie) Secure() *ResponseCookie {
	cookie.cookie.Secure = true
	return cookie
}

// HttpOnly hides the cookie from the page's scripts.
func (cookie *ResponseCookie) HttpOnly() *ResponseCookie {
	cookie.cookie.HttpOnly = true
	return cookie
}

// SameSiteStrict sends the cookie with requests from the site's own pages
// alone, not even when another site links to it.
func (cookie *ResponseCookie) SameSiteStrict() *ResponseCookie {
	cookie.cookie.SameSite = http.SameSiteStrictMode
	return cookie
}

// SameSiteLax sends the cookie with the site's own requests and when
// another site links to a page, but not with another site's forms or
// scripts: what a sign-in cookie usually wants.
func (cookie *ResponseCookie) SameSiteLax() *ResponseCookie {
	cookie.cookie.SameSite = http.SameSiteLaxMode
	return cookie
}

// SameSiteNone sends the cookie with requests from any site, as a widget
// embedded elsewhere needs. Browsers take it only with Secure, which it
// sets.
func (cookie *ResponseCookie) SameSiteNone() *ResponseCookie {
	cookie.cookie.SameSite = http.SameSiteNoneMode
	cookie.cookie.Secure = true
	return cookie
}

// Partitioned keeps a cookie that other sites' pages may send apart for
// each site that embeds this one, as browsers now ask of such cookies.
func (cookie *ResponseCookie) Partitioned() *ResponseCookie {
	cookie.cookie.Partitioned = true
	return cookie
}

// Clone is a copy of the cookie, to build another from it.
func (cookie *ResponseCookie) Clone() *ResponseCookie {
	copied := *cookie
	return &copied
}

// HTTPCookie is the cookie as Go's net/http holds it.
func (cookie *ResponseCookie) HTTPCookie() *http.Cookie {
	copied := cookie.cookie
	return &copied
}

// Write sets the cookie on writer's response, before its header goes out.
func (cookie *ResponseCookie) Write(writer http.ResponseWriter) {
	http.SetCookie(writer, cookie.HTTPCookie())
}
