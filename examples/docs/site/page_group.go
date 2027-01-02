package site

import "strconv"

// pageGroup is a group of a section's pages under a heading that folds it
// away: its icon, its name, how many pages it holds and a chevron. A group
// starts open when it holds the page at currentPath, so the reader sees
// where they are and can open the others as they need them. It is a
// details element, so it folds without a script and the browser opens it
// when a search of the page finds a link inside.
func pageGroup(heading *PageGroup, pages []DocumentationPage, currentPath LocationPath) IsComponent {
	group := Details(
		Summary(
			Span(Icon(heading.Icon()).BeforeParent()).Element().Style(pageGroupIconStyle...),
			Span(Translation(heading.Title)).Element().Style(pageGroupTitleStyle...),
			Span(Text(strconv.Itoa(len(pages)))).Element().Style(pageGroupCountStyle...),
			Span(Icon(LuChevronDown()).BeforeParent()).Element().Style(pageGroupChevronStyle...),
		).Element().Style(pageGroupSummaryStyle...),
		pageLinks(pages, currentPath).Style(pageGroupLinksStyle...),
	)
	if holdsPage(pages, currentPath) {
		group.Open()
	}
	return group.Element().Style(pageGroupStyle...)
}

// holdsPage reports whether the page at path is one of pages.
func holdsPage(pages []DocumentationPage, path LocationPath) bool {
	for _, page := range pages {
		if page.Path() == path {
			return true
		}
	}
	return false
}

// openGroup selects a part of a group's heading while the group is open.
var openGroup = SelectorParam("details[open] > summary")

var (
	pageGroupStyle        = []ApplyProp{Mt(1)}
	pageGroupSummaryStyle = []ApplyProp{
		CssFlex(), ItemsCenter(), Gap(2.5), Px(2), Py(1.5), RoundedMd(), CursorPointer(), ListNone(), SelectNone(),
		TextSm(), FontMedium(), TextColor(TokenInkSoft), Marker(Hidden()),
		Hover(TextColor(TokenInk), BgColor(TokenSurfaceSoft)),
		FocusVisible(OutlineSolid(), Outline(ValuePx(2)), OutlineOffset(ValuePx(-2)), OutlineColor(TokenHalo)),
		In(openGroup, TextColor(TokenInk)),
	}
	pageGroupIconStyle = []ApplyProp{
		CssFlex(), ItemsCenter(), JustifyCenter(), W(6), H(6), RoundedMd(), FlexNone(),
		TextColor(TokenPaletteInk), BgColor(TokenPaletteSurfaceSoft), Before(W(4), H(4)),
	}
	pageGroupTitleStyle   = []ApplyProp{Grow(), MinW(0), Truncate()}
	pageGroupCountStyle   = []ApplyProp{TextXs(), TextColor(TokenInkFaint), FontNormal(), TabularNums()}
	pageGroupChevronStyle = []ApplyProp{CssFlex(), TextColor(TokenInkFaint), TransitionTransform(), Duration(200), In(openGroup, ScaleY(-100)), Before(W(4), H(4))}
	pageGroupLinksStyle   = []ApplyProp{Mt(1), Mb(2), Ml(5), Pl(2), BorderL(), BorderColor(TokenEdgeFaint)}
)
