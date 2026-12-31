package gomix

import (
	"encoding/xml"
	"errors"
	"sort"
	"time"

	"github.com/raitucarp/gomix/element"
)

// FeedSettings describe an Atom feed: where it is served, its title and
// what it is about, and the entries it holds, asked for each time the
// feed is made.
type FeedSettings struct {
	Address     LocationPath
	Title       string
	Description string
	Entries     func() []FeedEntry
}

// FeedEntry is one entry of a feed: a page of the site, what it says and
// when it last changed.
type FeedEntry struct {
	Title   string
	Address LocationPath
	Summary string
	Updated time.Time
}

// Feed serves an Atom feed, newest entries first, and links it from the
// head of every page, so feed readers find it. It needs SiteAddress,
// since a feed gives whole addresses.
func Feed(settings FeedSettings) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return WebScope, func(params ...any) {
			app.web.files = append(app.web.files, generatedFile{settings.Address, mediaTypeAtomFeed, func() ([]byte, error) {
				return app.feed(settings)
			}})
			app.web.headElements = append(app.web.headElements,
				element.Link().Rel(element.RelAlternate).Type(mediaTypeAtomFeed).Title(settings.Title).Href(string(settings.Address)))
		}
	}
}

// The Atom elements a feed is written with.
type atomFeed struct {
	XMLName   xml.Name    `xml:"feed"`
	Namespace string      `xml:"xmlns,attr"`
	Title     string      `xml:"title"`
	Subtitle  string      `xml:"subtitle,omitempty"`
	Id        string      `xml:"id"`
	Updated   string      `xml:"updated"`
	Links     []atomLink  `xml:"link"`
	Author    atomAuthor  `xml:"author"`
	Entries   []atomEntry `xml:"entry"`
}

type atomLink struct {
	Relation string `xml:"rel,attr,omitempty"`
	Address  string `xml:"href,attr"`
}

type atomAuthor struct {
	Name string `xml:"name"`
}

type atomEntry struct {
	Title   string   `xml:"title"`
	Id      string   `xml:"id"`
	Updated string   `xml:"updated"`
	Link    atomLink `xml:"link"`
	Summary string   `xml:"summary,omitempty"`
}

// feed writes the feed.
func (app *Application) feed(settings FeedSettings) ([]byte, error) {
	if app.web.siteAddress == "" {
		return nil, errors.New("a feed needs SiteAddress")
	}
	entries := append([]FeedEntry{}, settings.Entries()...)
	sort.SliceStable(entries, func(i, j int) bool { return entries[i].Updated.After(entries[j].Updated) })
	home := absoluteAddress(app.web.siteAddress, "/")
	feed := atomFeed{
		Namespace: atomFeedsNamespace,
		Title:     settings.Title,
		Subtitle:  settings.Description,
		Id:        absoluteAddress(app.web.siteAddress, string(settings.Address)),
		Links: []atomLink{
			{Relation: "self", Address: absoluteAddress(app.web.siteAddress, string(settings.Address))},
			{Relation: string(element.RelAlternate), Address: home},
		},
		Author: atomAuthor{Name: app.name},
	}
	var newest time.Time
	for _, entry := range entries {
		address := absoluteAddress(app.web.siteAddress, publishedPath(string(entry.Address)))
		if entry.Updated.After(newest) {
			newest = entry.Updated
		}
		feed.Entries = append(feed.Entries, atomEntry{
			Title:   entry.Title,
			Id:      address,
			Updated: entry.Updated.UTC().Format(time.RFC3339),
			Link:    atomLink{Address: address},
			Summary: entry.Summary,
		})
	}
	if newest.IsZero() {
		newest = time.Unix(0, 0)
	}
	feed.Updated = newest.UTC().Format(time.RFC3339)
	data, err := xml.MarshalIndent(feed, "", "  ")
	if err != nil {
		return nil, err
	}
	return append([]byte(xml.Header), data...), nil
}
