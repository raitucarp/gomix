package gomix

import (
	"strconv"
	"time"

	"github.com/raitucarp/gomix/element"
)

// The robots meta values a page sends.
const (
	robotsNoIndex = "noindex"
	// robotsLargePreviews lets search results show the page's pictures
	// large.
	robotsLargePreviews = "max-image-preview:large"
)

// The kinds of thing a link preview reads a page as.
const (
	previewWebsite = "website"
	previewArticle = "article"
)

// searchHead is what the page tells search engines and link previews: a
// page kept out of results says so, and on a site with an address each
// page gives its canonical address, its preview and its structured data.
func (page *Page) searchHead(title string) []element.IsHeadElement {
	var head []element.IsHeadElement
	if !page.indexed() {
		head = append(head, element.Meta().Name(element.MetaNameRobots).Content(robotsNoIndex))
	}
	if page.siteAddress == "" {
		return head
	}
	address := absoluteAddress(page.siteAddress, publishedPath(page.requestPath()))
	if page.indexed() {
		head = append(head,
			element.Link().Rel(element.RelCanonical).Href(address),
			element.Meta().Name(element.MetaNameRobots).Content(robotsLargePreviews),
		)
		head = append(head, page.languageAlternates()...)
	}
	head = append(head, page.previewHead(title, address)...)
	if script := page.structuredDataScript(); script != nil {
		head = append(head, script)
	}
	return head
}

// previewHead is the page's link preview, in Open Graph and Twitter card
// tags.
func (page *Page) previewHead(title string, address string) []element.IsHeadElement {
	article := page.previewsAsArticle()
	kind := previewWebsite
	if article {
		kind = previewArticle
	}
	head := []element.IsHeadElement{
		element.Meta().Property(element.MetaPropertyType).Content(kind),
		element.Meta().Property(element.MetaPropertyTitle).Content(title),
		element.Meta().Property(element.MetaPropertyAddress).Content(address),
	}
	if page.siteName != "" {
		head = append(head, element.Meta().Property(element.MetaPropertySiteName).Content(page.siteName))
	}
	if page.description != "" {
		head = append(head, element.Meta().Property(element.MetaPropertyDescription).Content(page.description))
	}
	if article {
		head = append(head, element.Meta().Property(element.MetaPropertyModified).Content(page.modified.UTC().Format(time.RFC3339)))
	}
	card := "summary"
	if picture := page.socialImage; picture != nil {
		card = "summary_large_image"
		image := absoluteAddress(page.siteAddress, picture.address)
		head = append(head,
			element.Meta().Property(element.MetaPropertyImage).Content(image),
			element.Meta().Property(element.MetaPropertyImageWidth).Content(strconv.Itoa(picture.width)),
			element.Meta().Property(element.MetaPropertyImageHeight).Content(strconv.Itoa(picture.height)),
			element.Meta().Property(element.MetaPropertyImageAlt).Content(picture.description),
			element.Meta().Name(element.MetaNameTwitterImage).Content(image),
			element.Meta().Name(element.MetaNameTwitterImageAlt).Content(picture.description),
		)
	}
	return append(head, element.Meta().Name(element.MetaNameTwitterCard).Content(card))
}

// requestPath is the path the page is rendered for: the request's, which
// differs from the page's own when the page's path holds variables.
func (page *Page) requestPath() string {
	if page.request != nil && page.request.URL != nil && page.request.URL.Path != "" {
		return page.request.URL.Path
	}
	return string(page.path)
}

// previewsAsArticle reports whether a link preview reads the page as an
// article: a dated page, but not the home page, which stands for the
// whole site.
func (page *Page) previewsAsArticle() bool {
	return !page.modified.IsZero() && publishedPath(page.requestPath()) != "/"
}
