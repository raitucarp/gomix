package site

import (
	"sync"

	"golang.org/x/net/html"
)

// sidebar lists the pages of the current section, gathered under their
// groups: beside the page on wide screens, and in the site's menu on small
// ones. A sidebar is built once for each section and open group, and every
// page of the group takes a copy with its own page marked.
func sidebar(pages []DocumentationPage, current DocumentationPage) IsComponent {
	key := sidebarKey{section: current.Section.Path, group: current.Group}
	built, found := builtSidebars.Load(key)
	if !found {
		built, _ = builtSidebars.LoadOrStore(key, sectionSidebar(pages, current))
	}
	aside := built.(*HtmlElement).Clone()
	markCurrentPage(aside.GetNode(), string(current.Path()))
	return aside
}

// sidebarKey names a built sidebar: its section and the group it opens.
type sidebarKey struct {
	section LocationPath
	group   *PageGroup
}

// builtSidebars are the sidebars built so far, by key.
var builtSidebars sync.Map

// sectionSidebar is the sidebar of current's section, with current's
// group open and current marked.
func sectionSidebar(pages []DocumentationPage, current DocumentationPage) *HtmlElement {
	return Aside(
		Div(
			P(
				Span(Icon(sectionIcon(current.Section)).BeforeParent()).Element().Style(sidebarTitleIconStyle...),
				Translation(current.Section.Title),
			).Element().Style(sidebarTitleStyle...),
			sectionPages(pages, current.Section, current.Path()),
		).Element().Style(sidebarScrollStyle...),
	).Element().AriaLabelTranslation(current.Section.Title).Style(sidebarStyle...)
}

// markCurrentPage marks the links to currentPath under root as the current
// page, and only those. pageLinks marks a link last of all its attributes,
// so moving the mark leaves every link as pageLinks would have made it.
func markCurrentPage(root *html.Node, currentPath string) {
	for node := range root.Descendants() {
		if node.Type != html.ElementNode || node.Data != "a" {
			continue
		}
		link := CreateElementByNode(node)
		link.RemoveAttribute("aria-current")
		if link.GetAttribute("href") == currentPath {
			link.AriaCurrentPage()
		}
	}
}

// sectionPages lists a section's pages, those without a group first and
// then each group under a heading that folds it away, marking the page at
// currentPath.
func sectionPages(pages []DocumentationPage, section SiteSection, currentPath LocationPath) IsComponent {
	list := Div().Element().Style(sectionPagesStyle...)
	var groups []*PageGroup
	byGroup := map[*PageGroup][]DocumentationPage{}
	for _, page := range pagesIn(pages, section) {
		if _, seen := byGroup[page.Group]; !seen && page.Group != nil {
			groups = append(groups, page.Group)
		}
		byGroup[page.Group] = append(byGroup[page.Group], page)
	}
	if ungrouped := byGroup[nil]; len(ungrouped) > 0 {
		list.Children(pageLinks(ungrouped, currentPath))
	}
	for _, group := range groups {
		list.Children(pageGroup(group, byGroup[group], currentPath))
	}
	return list
}

// pageLinks is a list of links to pages, each named by its sidebar label
// and led by its page's icon, which the stylesheet draws before the label.
// The list styles its links, so a sidebar repeated on every page of a
// section carries, for each link, only its address, the class of its icon
// and its label. A link whose label is shorter than its page's title
// carries the title as a tooltip.
func pageLinks(pages []DocumentationPage, currentPath LocationPath) *HtmlElement {
	list := Ul().Element().Style(pageLinksStyle...)
	for _, page := range pages {
		label := page.sidebarLabel()
		link := A(Text(label)).Href(string(page.Path())).Element()
		if page.Icon != nil {
			link = A(Icon(page.Icon()).BeforeParent(), Text(label)).Href(string(page.Path())).Element()
		}
		Router(link).CurrentPage()
		if label != page.Title {
			link.Title(page.Title)
		}
		if page.Path() == currentPath {
			link.AriaCurrentPage()
		}
		list.Children(Li(link))
	}
	return list
}

// listLinks applies props to the links inside a list, from the list's own
// class, so the links need none.
func listLinks(props ...ApplyProp) ApplyProp {
	return AllDescendants(Is(append([]ApplyProp{SelectorParam("a")}, props...)...))
}

var (
	// In the drawer of small screens the sidebar fills the drawer, which
	// scrolls; beside the page it keeps its width and scrolls on its own.
	sidebarStyle          = []ApplyProp{Lg(W(60), FlexNone())}
	sidebarScrollStyle    = []ApplyProp{Lg(Sticky(), Top(16), MaxHScreen(), OverflowYAuto(), Py(10), Pr(2), Pb(24))}
	sidebarTitleStyle     = []ApplyProp{CssFlex(), ItemsCenter(), Gap(2.5), Px(2), TextSm(), FontSemibold(), TextColor(TokenInk), Mb(3)}
	sidebarTitleIconStyle = []ApplyProp{
		CssFlex(), ItemsCenter(), JustifyCenter(), W(7), H(7), RoundedLg(), TextColor(TokenPaletteOnFill), BgColor(TokenPaletteFill),
		Before(W(4), H(4)),
	}
	sectionPagesStyle = []ApplyProp{CssFlex(), FlexCol()}
	pageLinksStyle    = []ApplyProp{ListNone(), M(0), CssP(0), CssFlex(), FlexCol(), Gap(0.5), Mb(2), listLinks(pageLinkStyle...)}
	// A link's icon is its ::before, in the faint ink until the link is
	// the current page's. An icon in colours of its own stays an svg, as
	// big and as far from the label. The link truncates a label too long
	// for it.
	pageLinkStyle = []ApplyProp{
		Block(), Px(3), Py(1.5), RoundedMd(), TextSm(), TextColor(TokenInkSoft), NoUnderline(), Truncate(),
		BorderL(ValuePx(2)), BorderTransparent(), Hover(TextColor(TokenInk), BgColor(TokenSurfaceSoft)),
		Before(W(4), H(4), Me(2.5), TextColor(TokenInkFaint), Opacity(Number(0.9))),
		DirectChildren(Is(SelectorParam("svg"), InlineBlock(), W(4), H(4), Me(2.5), AlignMiddle())),
		Aria(SelectorParam("current=page"), TextColor(TokenPaletteInk), BgColor(TokenPaletteSurfaceSoft), FontMedium(),
			Before(TextColor(TokenPaletteInk))),
	}
)
