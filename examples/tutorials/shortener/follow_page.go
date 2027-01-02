package shortener

import "net/http"

// followPage sends the visitor on to the long link with a temporary
// redirect, so the browser goes there at once and asks again next time,
// when the link may have changed. The redirect's page, a link to the same
// place, is for the rare client that does not follow redirects.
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
	return page.Redirect(target).Temporary()
}
