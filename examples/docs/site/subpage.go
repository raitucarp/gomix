package site

// subpages are served in the site's frame but not listed in the
// navigation: the later pages of a long icon gallery, a font catalogue, or
// a fragment an htmx example loads.
var subpages []DocumentationPage

// RegisterSubpage adds a page that is served but not listed in the
// navigation; the page that links to it is the way in. Each page file
// calls it from init, like Register.
func RegisterSubpage(page Publishable) {
	subpages = append(subpages, withSourceFile(page.documentationPage(), 2))
}
