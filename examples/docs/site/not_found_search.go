package site

// notFoundSearch is the missing page's search: a wide box that opens the
// site's search palette. It has the focus when the page loads, so a reader
// can start typing at once; notFoundScript carries what they type into the
// palette.
func notFoundSearch(search *CommandModalComponent) IsComponent {
	trigger := CommandModalTrigger(search,
		Icon(LuSearch()),
		Span(Translation(SiteMessages.SearchTheDocumentation())).Element().Style(notFoundSearchLabelStyle...),
		KbdGroup(Kbd(Text("Ctrl")), Kbd(Text("K"))).SizeSm().Element().Style(notFoundSearchKeysStyle...),
	).Element()
	trigger.AddAttributeBool("autofocus")
	trigger.AddAttributeBool(notFoundSearchAttribute)
	return trigger.Style(notFoundSearchStyle...)
}

// notFoundSearchAttribute marks the missing page's search box for
// notFoundScript.
const notFoundSearchAttribute = "data-not-found-search"

var (
	notFoundSearchStyle = []ApplyProp{
		CssFlex(), ItemsCenter(), Gap(3), WFull(), MaxW(120), H(12), Px(4), RoundedFull(), Border(), BorderColor(TokenEdge),
		BgColor(TokenSurface), TextColor(TokenInkSoft), TextBase(), ShadowSm(), CursorPointer(),
		Hover(BorderColor(TokenPaletteEdge), TextColor(TokenInk)), Md(H(14), Px(5)),
	}
	notFoundSearchLabelStyle = []ApplyProp{Grow(), TextLeft()}
	notFoundSearchKeysStyle  = []ApplyProp{Hidden(), Sm(InlineFlex())}
)
