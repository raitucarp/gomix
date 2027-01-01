package shortener

import "net/http"

// followPage sends the visitor on to the long link. It sets the Location
// header and the status 302 Found before the page is written, and the
// browser goes there at once; the page itself, a link to the same place,
// is for the rare client that does not follow redirects.
func followPage(page *Page) IsComponent {
	address, err := ShortRoute.Address(page)
	target, found := links.Follow(address.Code)
	response := page.Response()
	if err != nil || !found {
		response.WriteHeader(http.StatusNotFound)
		return Stack(
			Heading(Text("No such link")).Size2xl(),
			StyledText(Text("This short link was never made, or the server has restarted since.")),
			Link(Text("Shorten a link")).Href(string(homePath)),
		).Gap(4)
	}
	response.Header().Set("Location", target)
	response.WriteHeader(http.StatusFound)
	return Link(Text("Continue to " + target)).Href(target)
}
