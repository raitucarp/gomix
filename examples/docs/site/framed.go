package site

// framed lays a documentation page out: the header, the section's
// navigation, the page with its trail and pager, the list of its headings,
// and the footer. Between two pages of a section the router swaps the
// page and its headings alone, leaving the section's navigation as it is;
// from another section it swaps the navigation too.
func framed(page *Page, pages []DocumentationPage, current DocumentationPage) IsComponent {
	article := Article(pageIllustration(current.Path()), current.Content()).Element().Style(articleStyle...)
	headings := headingsOf(article)
	menu := siteMenu(pages, current)
	return Div(
		skipLink(),
		header(page, current, menu),
		Router(Div(
			menu,
			Router(Div(
				Main(
					trail(current),
					article,
					pager(pages, current),
				).Element().Id(mainContentId).Style(mainStyle...),
				tableOfContents(headings),
			).Element().Style(Contents())).Outlet(string(current.Section.Path)),
		).Element().Style(bodyStyle...)).Outlet(pageOutlet),
		footer(pages),
	)
}

// pageOutlet names the part of every page below the header, which the
// router swaps when the next page is in another section or is not a
// documentation page.
const pageOutlet = "page"

// mainContentId is the id of the page's main content, which the skip link
// jumps to.
const mainContentId = "content"

var (
	bodyStyle = []ApplyProp{CssFlex(), MaxW(screenWidth), MxAuto(), Gap(10), Px(4), Md(Px(8))}
	mainStyle = []ApplyProp{Grow(), MinW(0), Py(10)}
	// A word too long for the line, such as a module path or a chain of
	// methods, breaks rather than widening the page on a phone.
	articleStyle = []ApplyProp{MaxW3xl(), WFull(), WrapBreakWord()}
)

// screenWidth is the widest the site gets, in spacing units.
const screenWidth = 360
