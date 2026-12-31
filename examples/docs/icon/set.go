package icon

import (
	"strconv"
	"strings"
)

// IconSetPage is everything an icon set's page shows.
type IconSetPage struct {
	// Directory is the set's module directory under icons/.
	Directory string
	Title     string
	// Package is the set's Go package name; Prefix starts the names of its
	// icon functions.
	Package string
	Prefix  string
	Summary string
	// Upstream is the project the SVG files come from, at Address; Version
	// is the release or commit they match.
	Upstream string
	Address  string
	Version  string
	// Licence is the SPDX expression of the upstream licence.
	Licence string
	// Attribution says what the licence asks of an app that shows the
	// icons, and anything else to know about using them.
	Attribution []string
	// Example is a live example of the set's icons.
	Example func() IsComponent
}

// modulePath is the import path of the icon modules' parent.
const modulePath = "github.com/raitucarp/gomix/icons/"

// registeredSets are the sets with a page, in registration order.
var registeredSets []IconSetPage

// RegisterSet adds a set's page to the Icons section, and the pages of its
// gallery when it does not fit on one.
func RegisterSet(set IconSetPage) {
	list, found := iconLists[set.Directory]
	if !found {
		panic("no icons registered for " + set.Directory + ": run go generate")
	}
	registeredSets = append(registeredSets, set)
	parts := splitGallery(list, set.Prefix)
	Register(DocumentationPage{
		Section: Icons,
		Order:   1,
		Slug:    set.slug(),
		Title:   set.Title,
		Summary: set.Summary,
		Icon:    setIcon(list.icons, set.Prefix),
		Content: func() IsComponent { return set.render(list, parts) },
	})
	if len(parts) < 2 {
		return
	}
	for index, part := range parts {
		RegisterSubpage(DocumentationPage{
			Section: Icons,
			Slug:    set.slug() + "/" + part.Slug,
			Title:   set.Title + " icons, " + part.Label,
			Summary: "Part of the " + set.Title + " gallery.",
			Content: func() IsComponent { return set.renderPart(len(list.icons), parts, index) },
		})
	}
}

// slug is the set's path below /icons/: its directory, with dots made
// dashes.
func (set IconSetPage) slug() string {
	return strings.ReplaceAll(set.Directory, ".", "-")
}

// path is where the set's page is served.
func (set IconSetPage) path() string {
	return string(Icons.Path) + set.slug()
}

func (set IconSetPage) render(list iconList, parts []galleryPart) IsComponent {
	count := strconv.Itoa(len(list.icons))
	blocks := []IsElement{
		Headline(set.Title),
		Lead(set.Summary),
		DataTable([]string{"", ""},
			[]string{"Module", modulePath + set.Directory},
			[]string{"Alias option", "-include=icons/" + set.Directory},
			[]string{"Go package", set.Package},
			[]string{"Name prefix", set.Prefix},
			[]string{"Icons", count},
			[]string{"Licence", set.Licence},
			[]string{"Upstream", set.Upstream + ", " + set.Version},
		),

		Subheading("Usage"),
		Paragraph("Add the module with go get " + modulePath + set.Directory + ", add icons/" + set.Directory + " to the -include option of your gomix alias line, and call any icon by its Go name. Every call returns a new svg element, which you style and place like any other element."),
		Example("Icons with styles", set.Example),

		Subheading("Licence and attribution"),
		Paragraph("The SVG files are the work of " + set.Upstream + ", under " + set.Licence + ", not under the gomix licence. The upstream licence is reproduced in icons/" + set.Directory + "/LICENSE, with any notice it requires in icons/" + set.Directory + "/NOTICE."),
	}
	if len(set.Attribution) > 0 {
		blocks = append(blocks, Bullets(set.Attribution...))
	}
	blocks = append(blocks, ExternalLink(set.Upstream, set.Address), Subheading("Gallery"))
	if len(parts) < 2 {
		blocks = append(blocks,
			Paragraph("All "+count+" icons, by Go name."),
			gallery(list.icons),
		)
		return Content(blocks...)
	}
	blocks = append(blocks,
		Paragraph("All "+count+" icons do not fit on one page, so the gallery has "+strconv.Itoa(len(parts))+" pages, by the first letter of the name after the "+set.Prefix+" prefix."),
		set.partLinks(parts, -1),
	)
	return Content(blocks...)
}

// renderPart shows one page of a gallery split over several.
func (set IconSetPage) renderPart(total int, parts []galleryPart, current int) IsComponent {
	part := parts[current]
	return Content(
		Headline(set.Title+" icons, "+part.Label),
		Lead(strconv.Itoa(len(part.Icons))+" of the "+strconv.Itoa(total)+" icons of "+set.Title+", by Go name."),
		Paragraph("Licence, module and usage are on the "+set.Title+" page."),
		A(Text("Back to "+set.Title)).Href(set.path()).Element().Style(partLinkStyle...),
		set.partLinks(parts, current),
		gallery(part.Icons),
	)
}

// partLinks links every page of a split gallery; current, if not -1, is
// the page being read.
func (set IconSetPage) partLinks(parts []galleryPart, current int) *HtmlElement {
	list := Ul().Element().Style(partListStyle...)
	for index, part := range parts {
		link := A(Text(part.Label)).Href(set.path() + "/" + part.Slug).Element().Style(partLinkStyle...)
		if index == current {
			link.Aria("current", "page")
		}
		list.Children(Li(link))
	}
	return list
}

// setIcon draws a set in the sidebar with one of its own icons, the first
// of the samples its card shows, so the sidebar previews each set's style.
func setIcon(icons []GalleryIcon, prefix string) func() IsComponent {
	samples := samplesOf(icons, prefix)
	if len(samples) == 0 {
		return nil
	}
	first := samples[0]
	return func() IsComponent { return first.Icon() }
}
