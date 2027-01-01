package microblog

import "net/http"

// seeOther sends the browser on to address with 303 See Other, so a
// reload after a form does not send the form again.
func seeOther(page *Page, address string) IsComponent {
	page.Response().Header().Set("Location", address)
	page.Response().WriteHeader(http.StatusSeeOther)
	return Link(Text("Continue")).Href(address)
}
