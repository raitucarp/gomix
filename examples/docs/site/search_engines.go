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
// and a feed of its guides and tutorials.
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
	}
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
		SchemaStep(page.Section.Title, siteAddress+string(page.Section.Path)),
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
