package site

import "slices"

// siteSummary describes the site to pages that do not describe
// themselves, and to search engines.
const siteSummary = "gomix is a Go framework for the web: typed HTML, utility styles, themes and components, rendered on the server or as a static site."

// Routes serves the home page, every registered page and subpage in the
// site's frame, a gallery for each section without a page of its own, the
// parts of pages loaded later, and the web parameters pages registered.
func Routes() []AppParam {
	pages := Pages()
	routes := []AppParam{
		SiteLanguages(siteLanguages...),
		Theme(siteTheme),
		typefaces(),
		publicFiles(),
		Favicon("/favicon.svg"),
		BrowserColor("#ffffff", "#111113"),
		Description(siteSummary),
		JavaScripts(colorSchemeScript, tableOfContentsScript, playgroundScript, templatePreviewScript, notFoundScript, lazyStylesheetsScript),
		WebAddons(
			HighlightAddon(HighlightLight(HighlightStyleGitHub), HighlightDark(HighlightStyleGitHubDark), HighlightTabSize(2)),
			MotionAddon(), MathAddon(), ChartAddon(), MapAddon(), ThreeAddon(), DiagramAddon(),
			RouterAddon(RouterViewTransitions()), StateAddon(),
			HyperScriptAddon(HyperScriptExtensionComponent, HyperScriptExtensionWorker),
		),
		Layout(Frame()),
		NotFoundPage(PageTitle("Page not found"), PageComponent(notFound)),
		PageAt("/", append([]AppParam{PageTitle("Build the web in Go"), PageComponent(landing)}, homePageParameters()...)...),
	}
	listed := append([]DocumentationPage{}, pages...)
	for _, section := range sections {
		if !hasIndex(pages, section) {
			listed = append(listed, sectionIndex(pages, section))
		}
	}
	routes = append(append(routes, searchEngineParameters(pages, listed)...), pageCards())
	for _, documentationPage := range append(listed, subpages...) {
		parameters := []AppParam{
			PageTitle(documentationPage.Title),
			PageComponent(func(page *Page) IsComponent { return framed(page, pages, documentationPage) }),
		}
		if slices.Contains(untranslatedSections, documentationPage.Section) {
			parameters = append(parameters, PageLanguages(LanguageEnglish))
		}
		if documentationPage.Summary != "" {
			parameters = append(parameters, PageDescription(documentationPage.Summary))
		}
		parameters = append(parameters, pageSearchParameters(pages, documentationPage)...)
		routes = append(routes, PageAt(documentationPage.Path(), append(parameters, documentationPage.Parameters...)...))
	}
	routes = append(routes, pageFragments(pages)...)
	return append(routes, webParameters...)
}
