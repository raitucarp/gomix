package gomix

import (
	"net/http"

	"github.com/raitucarp/gomix/element"
)

// PageRedirect sends the reader on from a page to another address. A
// page's component returns it in place of its content; see Page.Redirect.
type PageRedirect struct {
	page    *Page
	address string
	status  StatusCode
	// withoutReload answers htmx with HeaderHtmxLocation rather than
	// HeaderHtmxRedirect.
	withoutReload bool
	// link is what the page shows a client that does not follow the
	// redirect on its own.
	link *element.HtmlElement
}

// Redirect sends the reader on to address, a path in the site or a whole
// address elsewhere, and is what the page's component returns in its
// place. It answers with StatusSeeOther unless a method below chooses
// otherwise: the way to answer a form, because the browser gets the
// address rather than posting again, so a reload or the back button does
// not send the form twice. On a page in another language than the
// default, a path in the site leads to the same language, as the page's
// links do. A request from htmx, which would follow a redirect itself and
// swap the page it lands on in, is answered with HeaderHtmxRedirect, so
// the whole browser goes to the address.
//
//	if draft.Valid() {
//		return page.Redirect(BookingRoute.Href(BookingAddress{Reference: reference}))
//	}
//
//	PageAt("/old-menu", PageComponent(func(page *Page) IsComponent {
//		return page.Redirect("/menu").Permanent()
//	}))
func (page *Page) Redirect(address string) *PageRedirect {
	redirect := &PageRedirect{
		page:    page,
		address: address,
		status:  StatusSeeOther,
		link:    element.A(element.Text(address)).Href(address).Element(),
	}
	page.redirect = redirect
	return redirect
}

// SeeOther answers with StatusSeeOther, as Redirect does unless told
// otherwise: the browser gets the address, whatever the request's method.
func (redirect *PageRedirect) SeeOther() *PageRedirect {
	redirect.status = StatusSeeOther
	return redirect
}

// Temporary answers with StatusTemporaryRedirect: the page is at the
// address for now, and the browser asks it the same way, posting again
// what it posted.
func (redirect *PageRedirect) Temporary() *PageRedirect {
	redirect.status = StatusTemporaryRedirect
	return redirect
}

// Permanent answers with StatusPermanentRedirect: the page has moved to
// the address for good, so browsers and search engines remember the new
// one, and the browser asks it the same way, posting again what it
// posted.
func (redirect *PageRedirect) Permanent() *PageRedirect {
	redirect.status = StatusPermanentRedirect
	return redirect
}

// WithoutReload answers a request from htmx with HeaderHtmxLocation: htmx
// gets the address and swaps it into the page, as a boosted link does,
// without a full page load. Other requests are redirected as before.
func (redirect *PageRedirect) WithoutReload() *PageRedirect {
	redirect.withoutReload = true
	return redirect
}

// Element is the link to the address the page shows a client that does
// not follow the redirect on its own.
func (redirect *PageRedirect) Element() *element.HtmlElement {
	return redirect.link
}

// send writes the redirect's headers and status, before the page's body.
func (redirect *PageRedirect) send(writer http.ResponseWriter, request *http.Request) {
	page := redirect.page
	address := localAddress(redirect.address, page.Language(), page.Languages(), page.addressLanguages)
	header := writer.Header()
	header.Add(string(HeaderVary), string(HeaderHtmxRequest))
	if fromHtmx(request) {
		name := HeaderHtmxRedirect
		if redirect.withoutReload {
			name = HeaderHtmxLocation
		}
		header.Set(string(name), address)
		return
	}
	header.Set(string(HeaderLocation), address)
	writer.WriteHeader(int(redirect.status))
}
