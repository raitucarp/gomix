package site

// framed lays a documentation page out: the header, the section's
// navigation, the page with its trail and pager, the list of its headings,
// and the footer.
func framed(pages []DocumentationPage, current DocumentationPage) IsComponent {
	article := Article(pageIllustration(current.Path()), current.Content()).Element().Style(articleStyle...)
	headings := headingsOf(article)
	return Div(
		skipLink(),
		header(pages, current.Section, current.SourceFile),
		Div(
			sidebar(pages, current),
			Main(
				trail(current),
				article,
				pager(pages, current),
			).Element().Id(mainContentId).Style(mainStyle...),
			tableOfContents(headings),
		).Element().Style(bodyStyle...),
		footer(pages),
	)
}

// mainContentId is the id of the page's main content, which the skip link
// jumps to.
const mainContentId = "content"

var (
	bodyStyle    = []ApplyProp{CssFlex(), MaxW(screenWidth), MxAuto(), Gap(10), Px(4), Md(Px(8))}
	mainStyle    = []ApplyProp{Grow(), MinW(0), Py(10)}
	articleStyle = []ApplyProp{MaxW3xl(), WFull()}
)

// screenWidth is the widest the site gets, in spacing units.
const screenWidth = 360
