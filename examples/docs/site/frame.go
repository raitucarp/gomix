package site

// Frame is the layout every page shares; the page fills its slot.
func Frame() IsComponent {
	frame := Div(Slot().Element()).Element().Style(frameStyle...)
	SetPalette(frame, PaletteBlue)
	return frame
}

// framed lays a page out with the header, its section's navigation, links
// to the pages before and after it, and the footer.
func framed(pages []DocumentationPage, current DocumentationPage) IsComponent {
	return Div(
		header(pages, current),
		Div(
			sidebar(pages, current),
			Main(
				Article(current.Content().Element()).Element().Style(articleStyle...),
				pager(pages, current),
				footer(pages),
			).Element().Style(mainStyle...),
		).Element().Style(bodyStyle...),
	)
}

func header(pages []DocumentationPage, current DocumentationPage) *HtmlElement {
	navigation := Nav().Element().Style(navigationStyle...)
	for _, section := range sections {
		if first := pagesIn(pages, section); len(first) > 0 {
			navigation.Children(navigationEntry(section.Title, first[0].Path(), section == current.Section))
		}
	}
	return Header(
		Div(
			A(Text("gomix")).Href("/").Element().Style(brandStyle...),
			navigation,
		).Element().Style(headerInnerStyle...),
	).Element().Style(headerStyle...)
}

func sidebar(pages []DocumentationPage, current DocumentationPage) *HtmlElement {
	list := Ul().Element().Style(sidebarListStyle...)
	for _, page := range pagesIn(pages, current.Section) {
		list.Children(Li(navigationEntry(page.Title, page.Path(), page.Path() == current.Path())))
	}
	return Aside(
		P(Text(current.Section.Title)).Element().Style(sidebarTitleStyle...),
		list,
	).Element().Style(sidebarStyle...)
}

func pager(pages []DocumentationPage, current DocumentationPage) *HtmlElement {
	bar := Nav().Element().Style(pagerStyle...)
	for index, page := range pages {
		if page.Path() != current.Path() {
			continue
		}
		if index > 0 {
			bar.Children(navigationEntry("← "+pages[index-1].Title, pages[index-1].Path(), false))
		} else {
			bar.Children(Span())
		}
		if index < len(pages)-1 {
			bar.Children(navigationEntry(pages[index+1].Title+" →", pages[index+1].Path(), false))
		}
	}
	return bar
}

func footer(pages []DocumentationPage) *HtmlElement {
	credits := LocationPath("/credits")
	for _, page := range pages {
		if page.Slug == "credits" {
			credits = page.Path()
		}
	}
	return Footer(
		Text("MIT licensed. Colours from Radix Colors. "),
		navigationEntry("Credits", credits, false),
	).Element().Style(footerStyle...)
}

func navigationEntry(text string, address LocationPath, current bool) *HtmlElement {
	link := A(Text(text)).Href(string(address)).Element().Style(navigationLink...)
	if current {
		link.Aria("current", "page")
	}
	return link
}

func notFound(*Page) IsComponent {
	return Content(
		Headline("Page not found"),
		Lead("There is no page at this address."),
		A(Text("Go to the start page")).Href("/").Element().Style(linkStyle...),
	)
}
