package site

// searchModal is the dialog of the site's search: a command palette of
// every page, by section. Control K or Command K opens it. The list of
// pages is long, so a page holds the palette without it, and htmx loads
// it from searchListAddress the first time the palette shows.
func searchModal() *CommandModalComponent {
	palette := searchPalette()
	Htmx(palette).
		Get(searchListAddress).
		TriggerWith(HtmxOn(HtmxIntersect).Once()).
		Select("style, " + commandListSelector).
		Target(HtmxFind(commandListSelector)).
		SwapOuterHTML()
	return CommandModal(palette).Hotkey("k")
}

// searchListAddress is where the static site holds the search's list.
const searchListAddress = "/search/list/"

// commandListSelector picks out a command palette's list of commands.
const commandListSelector = "[data-scope=command][data-part=list]"

// searchPalette is the search's command palette, listing the groups given:
// none on a page, every page by section in searchList.
func searchPalette(groups ...CommandEntry) *CommandRootComponent {
	return Command("site-search", groups...).
		LabelTranslation(SiteMessages.SearchTheDocumentation()).
		PlaceholderTranslation(SiteMessages.SearchPlaceholder()).
		EmptyTranslation(SiteMessages.NothingMatches())
}

// searchList is the fragment htmx loads into the search: its palette with
// every page, by section, so its list replaces the empty one.
func searchList(pages []DocumentationPage) IsComponent {
	var groups []CommandEntry
	for _, section := range sections {
		var items []*CommandItemComponent
		for _, page := range pagesIn(pages, section) {
			item := CommandItem(string(page.Path()), page.Title).Href(string(page.Path()))
			if page.Summary != "" {
				item.Keywords(page.Summary)
			}
			if page.Group != nil {
				item.Keywords(page.Group.Title.String())
			}
			items = append(items, item)
		}
		if len(items) > 0 {
			groups = append(groups, CommandItemGroup(section.Title.String(), items...))
		}
	}
	return searchPalette(groups...)
}

// searchTrigger opens the search: a field-like button with its shortcut.
// Its label shows on the widest screens alone, so the button is named by
// the same words for assistive technology on every screen, and the keys of
// the shortcut stay out of its name.
func searchTrigger(modal *CommandModalComponent) IsComponent {
	return CommandModalTrigger(modal,
		Icon(LuSearch()).FromStylesheet(),
		Span(Translation(SiteMessages.Search())).Element().Style(searchLabelStyle...),
		KbdGroup(Kbd(Text("Ctrl")), Kbd(Text("K"))).SizeSm().Element().Style(searchKeysStyle...),
	).Element().AriaLabelTranslation(SiteMessages.Search()).Style(searchTriggerStyle...)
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
