package site

// searchModal is the dialog of the site's search: a command palette of
// every page, by section. Control K or Command K opens it.
func searchModal(pages []DocumentationPage) *CommandModalComponent {
	var groups []CommandEntry
	for _, section := range sections {
		var items []*CommandItemComponent
		for _, page := range pagesIn(pages, section) {
			item := CommandItem(string(page.Path()), page.Title).Href(string(page.Path()))
			if page.Summary != "" {
				item.Keywords(page.Summary)
			}
			if page.Group != "" {
				item.Keywords(page.Group)
			}
			items = append(items, item)
		}
		if len(items) > 0 {
			groups = append(groups, CommandItemGroup(section.Title, items...))
		}
	}
	palette := Command("site-search", groups...).
		Label("Search the documentation").
		Placeholder("Search pages, components and packages").
		Empty("Nothing matches.")
	return CommandModal(palette).Hotkey("k")
}

// searchTrigger opens the search: a field-like button with its shortcut.
func searchTrigger(modal *CommandModalComponent) IsComponent {
	return CommandModalTrigger(modal,
		Icon(LuSearch()),
		Span(Text("Search")).Element().Style(searchLabelStyle...),
		KbdGroup(Kbd(Text("Ctrl")), Kbd(Text("K"))).SizeSm().Element().Style(searchKeysStyle...),
	).Element().Style(searchTriggerStyle...)
}

var (
	searchTriggerStyle = []ApplyProp{
		CssFlex(), ItemsCenter(), Gap(2), H(9), Px(3), RoundedFull(), Border(), BorderColor(TokenEdgeFaint),
		BgColor(TokenSurfaceSoft), TextColor(TokenInkSoft), TextSm(), CursorPointer(),
		Hover(BorderColor(TokenEdge), TextColor(TokenInk)), TwoXl(W(56)),
	}
	searchLabelStyle = []ApplyProp{Hidden(), TwoXl(Inline()), Grow(), TextLeft()}
	searchKeysStyle  = []ApplyProp{Hidden(), TwoXl(InlineFlex())}
)
