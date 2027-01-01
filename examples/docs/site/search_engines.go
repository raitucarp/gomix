package site

import "time"

// siteAddress is where the site is published.
const siteAddress = "https://gomix.raitucarp.name"

// The site's names in search results: its own, and a longer one to fall
// back on.
const (
	siteName          = "gomix"
	siteAlternateName = "gomix documentation"
)

// feedAddress is where the feed of guides and tutorials is served.
const feedAddress LocationPath = "/feed.xml"

// licenseAddress is the text of gomix's licence.
const licenseAddress = sourceAddress + "/blob/main/LICENSE"

// searchEngineParameters tell search engines and link previews about the
// site: where it lives, its pages in a sitemap, what crawlers may fetch,
// a feed of its guides and tutorials, and an index for language models.
func searchEngineParameters(pages []DocumentationPage, listed []DocumentationPage) []AppParam {
	return []AppParam{
		SiteAddress(siteAddress),
		Sitemap(),
		Robots(RobotsDisallowFragments()),
		Feed(FeedSettings{
			Address:     feedAddress,
			Title:       "gomix guides and tutorials",
			Description: "New and changed guides and tutorials for gomix, the Go framework for the web.",
			Entries:     func() []FeedEntry { return feedEntries(pages, listed) },
		}),
		LanguageModelIndex(LanguageModelIndexSettings{
			Title:    siteName,
			Summary:  siteSummary,
			Details:  languageModelDetails,
			Sections: languageModelSections(listed),
		}),
	}
}

// languageModelDetails tell a language model what it most needs to write
// gomix code well.
const languageModelDetails = "gomix code is plain Go. Pages, elements, styles and components are typed builders, so there are no templates and no class strings. " +
	"Examples on these pages are written without package qualifiers: run `go run github.com/raitucarp/gomix/cmd/gomix alias` in a package to generate the aliases that allow it. " +
	"Each page also shows the Go source that renders it."

// languageModelSections are the site's sections in navigation order, each
// with its pages and their summaries, the section's own page first.
func languageModelSections(listed []DocumentationPage) []LanguageModelSection {
	var found []LanguageModelSection
	for _, section := range sections {
		var links []LanguageModelLink
		for _, page := range pagesIn(listed, section) {
			link := LanguageModelLink{Title: page.Title, Address: page.Path(), Description: page.Summary}
			if page.Path() == section.Path {
				links = append([]LanguageModelLink{link}, links...)
				continue
			}
			links = append(links, link)
		}
		if len(links) > 0 {
			found = append(found, LanguageModelSection{Title: section.Title.String(), Links: links})
		}
	}
	return found
}

// feedEntries are the guides and tutorials git can date.
func feedEntries(pages []DocumentationPage, listed []DocumentationPage) []FeedEntry {
	var entries []FeedEntry
	for _, page := range listed {
		if page.Section != Guides && page.Section != Tutorials {
			continue
		}
		updated := pageDate(pages, page)
		if updated.IsZero() {
			continue
		}
		entries = append(entries, FeedEntry{Title: page.Title, Address: page.Path(), Summary: page.Summary, Updated: updated})
	}
	return entries
}

// pageSearchParameters date a page and describe it in the schema.org
// vocabulary: where it sits in the site, and the article it is.
func pageSearchParameters(pages []DocumentationPage, page DocumentationPage) []AppParam {
	modified := pageDate(pages, page)
	parameters := []AppParam{PageStructuredData(pageBreadcrumbs(page), pageArticle(page, modified))}
	if !modified.IsZero() {
		parameters = append(parameters, PageModified(modified))
	}
	return parameters
}

// sitePublisher is who publishes the site, with its pages elsewhere.
func sitePublisher() *SchemaOrganization {
	return &SchemaOrganization{
		Name:      siteName,
		Address:   siteAddress + "/",
		Logo:      siteAddress + "/favicon.svg",
		Elsewhere: []string{sourceAddress, packageDocumentationAddress},
	}
}

// homePageParameters date the home page and describe the site.
func homePageParameters() []AppParam {
	parameters := []AppParam{siteDescription()}
	if modified := homePageDate(); !modified.IsZero() {
		parameters = append(parameters, PageModified(modified))
	}
	return parameters
}

// siteDescription is the home page's structured data: the site, for its
// name in search results, and the library it documents.
func siteDescription() AppParam {
	return PageStructuredData(
		SchemaWebSite{
			Name:          siteName,
			AlternateName: siteAlternateName,
			Address:       siteAddress + "/",
			Language:      "en",
			Publisher:     sitePublisher(),
		},
		SchemaSoftwareSourceCode{
			Name:        siteName,
			Description: siteSummary,
			Address:     siteAddress + "/",
			Repository:  sourceAddress,
			Language:    "Go",
			License:     licenseAddress,
			Author:      sitePublisher(),
		},
	)
}

// pageBreadcrumbs is the way down to a page: home, its section, then the
// page, unless the page is the section's own.
func pageBreadcrumbs(page DocumentationPage) SchemaBreadcrumbList {
	steps := []SchemaListItem{
		SchemaStep("Home", siteAddress+"/"),
		SchemaStep(page.Section.Title.String(), siteAddress+string(page.Section.Path)),
	}
	if page.Path() != page.Section.Path {
		steps = append(steps, SchemaStep(page.Title, ""))
	}
	return SchemaBreadcrumbs(steps...)
}

// pageArticle describes a page as a technical article.
func pageArticle(page DocumentationPage, modified time.Time) SchemaTechArticle {
	return SchemaTechArticle{
		Headline:    page.Title,
		Description: page.Summary,
		Address:     siteAddress + string(page.Path()) + trailingSlash(page.Path()),
		Modified:    modified,
		Language:    "en",
		Author:      sitePublisher(),
		Publisher:   sitePublisher(),
	}
}

// trailingSlash is the slash a static site's address of path ends in,
// when path has none.
func trailingSlash(path LocationPath) string {
	if len(path) > 0 && path[len(path)-1] == '/' {
		return ""
	}
	return "/"
}
