package gomix

import (
	"encoding/xml"
	"errors"
	"time"
)

// sitemapAddress is where the sitemap is served.
const sitemapAddress LocationPath = "/sitemap.xml"

// The media types of the files search engines read.
const (
	mediaTypeXml       = "application/xml"
	mediaTypeText      = "text/plain; charset=utf-8"
	mediaTypeAtomFeed  = "application/atom+xml"
	sitemapsNamespace  = "http://www.sitemaps.org/schemas/sitemap/0.9"
	atomFeedsNamespace = "http://www.w3.org/2005/Atom"
)

// Sitemap lists every page search engines may show at /sitemap.xml, with
// the date each last changed when PageModified gives it. It needs
// SiteAddress, since a sitemap gives whole addresses.
func Sitemap() AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return WebScope, func(params ...any) {
			app.web.sitemap = true
			app.web.files = append(app.web.files, generatedFile{sitemapAddress, mediaTypeXml, app.sitemap})
		}
	}
}

// sitemapList and sitemapEntry are the sitemap protocol's urlset and url.
type sitemapList struct {
	XMLName   xml.Name       `xml:"urlset"`
	Namespace string         `xml:"xmlns,attr"`
	Entries   []sitemapEntry `xml:"url"`
}

type sitemapEntry struct {
	Address  string `xml:"loc"`
	Modified string `xml:"lastmod,omitempty"`
}

// sitemap writes the sitemap of the app's indexed pages, each address
// once.
func (app *Application) sitemap() ([]byte, error) {
	if app.web.siteAddress == "" {
		return nil, errors.New("a sitemap needs SiteAddress")
	}
	list := sitemapList{Namespace: sitemapsNamespace}
	seen := map[string]bool{}
	for _, page := range app.flattenPages() {
		if !page.indexed() {
			continue
		}
		paths := page.staticGenerationPaths
		if len(paths) == 0 {
			paths = []string{string(page.path)}
		}
		for _, path := range paths {
			address := absoluteAddress(app.web.siteAddress, publishedPath(path))
			if seen[address] {
				continue
			}
			seen[address] = true
			entry := sitemapEntry{Address: address}
			if !page.modified.IsZero() {
				entry.Modified = page.modified.UTC().Format(time.RFC3339)
			}
			list.Entries = append(list.Entries, entry)
		}
	}
	data, err := xml.MarshalIndent(list, "", "  ")
	if err != nil {
		return nil, err
	}
	return append([]byte(xml.Header), data...), nil
}
