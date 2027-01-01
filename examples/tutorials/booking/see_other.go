package booking

import "net/http"

// seeOther sends the browser on to address with 303 See Other, which
// tells it to get the new address rather than post again. After a
// booking this is what keeps a reload or the back button from booking
// twice: the form's post is answered with a redirect, and the page the
// browser ends on is one it can get as often as it likes.
func seeOther(page *Page, address string) IsComponent {
	page.Response().Header().Set("Location", address)
	page.Response().WriteHeader(http.StatusSeeOther)
	return Link(Text("Continue")).Href(address)
}
