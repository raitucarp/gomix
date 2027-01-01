package element

import (
	"strings"

	"golang.org/x/net/html"
)

type LinkRelationship string

const (
	RelAlternate      LinkRelationship = "alternate"
	RelAppleTouchIcon LinkRelationship = "apple-touch-icon"
	RelAuthor         LinkRelationship = "author"
	// RelCanonical names the one address of a page reached by several.
	RelCanonical   LinkRelationship = "canonical"
	RelDnsPrefetch LinkRelationship = "dns-prefetch"
	RelHelp        LinkRelationship = "help"
	RelIcon        LinkRelationship = "icon"
	RelLicense     LinkRelationship = "license"
	RelManifest    LinkRelationship = "manifest"
	RelNext        LinkRelationship = "next"
	RelPingback    LinkRelationship = "pingback"
	RelPreconnect  LinkRelationship = "preconnect"
	RelPrefetch    LinkRelationship = "prefetch"
	RelPreload     LinkRelationship = "preload"
	RelPrerender   LinkRelationship = "prerender"
	RelPrev        LinkRelationship = "prev"
	RelSearch      LinkRelationship = "search"
	RelStylesheet  LinkRelationship = "stylesheet"
)

type link struct {
	el *HtmlElement
}

func (l *link) CrossOrigin(crossorigin CrossOrigin) *link {
	l.el.AddAttribute("crossorigin", string(crossorigin))
	return l
}

func (l *link) Href(url string) *link {
	l.el.AddAttribute("href", url)
	return l
}

// HrefLang says the language of the resource the link points at.
//
//gomix:noshortcuts
func (l *link) HrefLang(code LanguageCode) *link {
	l.el.AddAttribute("hreflang", string(code))
	return l
}

// Media limits the link to readers whose device matches query, as a
// stylesheet for printing does with Media().Print().
func (l *link) Media(query MediaQuery) *link {
	l.el.AddAttribute("media", query.String())
	return l
}

func (l *link) ReferrerPolicy(policy RefererPolicy) *link {
	l.el.AddAttribute("referrerpolicy", string(policy))
	return l
}

func (l *link) Rel(rel LinkRelationship) *link {
	l.el.AddAttribute("rel", string(rel))
	return l
}

// Sizes says how large the linked icon is, in one or more sizes:
// Sizes(IconSquare(16), IconSquare(32)).
func (l *link) Sizes(sizes ...IconSize) *link {
	written := make([]string, len(sizes))
	for index, size := range sizes {
		written[index] = string(size)
	}
	l.el.AddAttribute("sizes", strings.Join(written, " "))
	return l
}

// SizesAny says the linked icon scales to any size, as an SVG does.
func (l *link) SizesAny() *link {
	return l.Sizes(IconSizeAny)
}

// Type says the kind of file the link points at.
func (l *link) Type(mediaType MediaType) *link {
	l.el.AddAttribute("type", string(mediaType))
	return l
}

// Title names what the link leads to, as a feed's name does for a link
// to it with RelAlternate.
func (l *link) Title(title string) *link {
	l.el.AddAttribute("title", title)
	return l
}
func (l *link) InsideHead()           {}
func (l *link) Element() *HtmlElement { return l.el }
func (l *link) Render() string        { return l.el.Render() }

func Link() *link {
	el := &HtmlElement{
		node: &html.Node{
			Type: html.ElementNode,
			Data: "link",
		},
	}

	l := &link{el: el}

	return l
}

// LinkDestination is the kind of resource a preload fetches.
type LinkDestination string

const (
	AsAudio    LinkDestination = "audio"
	AsDocument LinkDestination = "document"
	AsEmbed    LinkDestination = "embed"
	AsFetch    LinkDestination = "fetch"
	AsFont     LinkDestination = "font"
	AsImage    LinkDestination = "image"
	AsObject   LinkDestination = "object"
	AsScript   LinkDestination = "script"
	AsStyle    LinkDestination = "style"
	AsTrack    LinkDestination = "track"
	AsVideo    LinkDestination = "video"
	AsWorker   LinkDestination = "worker"
)

// As sets the kind of resource a preload or a module preload fetches.
func (l *link) As(destination LinkDestination) *link {
	l.el.AddAttribute("as", string(destination))
	return l
}

// Blocking holds the page's rendering back until the resource has loaded.
func (l *link) Blocking() *link {
	l.el.AddAttribute("blocking", "render")
	return l
}

// Disabled turns a stylesheet link off.
func (l *link) Disabled() *link {
	l.el.AddAttributeBool("disabled")
	return l
}

// FetchPriority sets the priority of the resource's fetch.
func (l *link) FetchPriority(priority FetchPriority) *link {
	l.el.AddAttribute("fetchpriority", string(priority))
	return l
}

// ImageSizes sets the sizes of the image a preload fetches, as for an
// img's sizes.
func (l *link) ImageSizes(sizes SourceSizes) *link {
	l.el.AddAttribute("imagesizes", sizes.String())
	return l
}

// ImageSrcSet sets the candidates of the image a preload fetches, as for
// an img's srcset.
func (l *link) ImageSrcSet(set SourceSet) *link {
	l.el.AddAttribute("imagesrcset", set.String())
	return l
}

// Integrity sets the hashes the fetched resource must match one of, or
// the browser refuses it: Integrity(SHA384Integrity(content)).
func (l *link) Integrity(hashes ...IntegrityHash) *link {
	l.el.AddAttribute("integrity", integrityList(hashes))
	return l
}
