package site

// packageDocumentationAddress is gomix's page on the Go package site.
const packageDocumentationAddress = "https://pkg.go.dev/github.com/raitucarp/gomix"

// footerProjectLinks are the project's places outside the site, as icon
// buttons named for screen readers: the source, the Go package
// documentation and the issue tracker, then the site's feed.
func footerProjectLinks() IsComponent {
	return Div(
		IconButton("", Icon(LuGithub()).FromStylesheet()).LabelTranslation(SiteMessages.GomixOnGitHub()).VariantOutline().SizeSm().AsLink(sourceAddress),
		IconButton("", Icon(LuPackage()).FromStylesheet()).LabelTranslation(SiteMessages.GomixOnThePackageSite()).VariantOutline().SizeSm().AsLink(packageDocumentationAddress),
		IconButton("", Icon(LuBug()).FromStylesheet()).LabelTranslation(SiteMessages.ReportAnIssue()).VariantOutline().SizeSm().AsLink(sourceAddress+"/issues"),
		IconButton("", Icon(LuRss()).FromStylesheet()).LabelTranslation(SiteMessages.FeedOfGuides()).VariantOutline().SizeSm().AsLink(string(feedAddress)),
	).Element().Style(footerProjectLinksStyle...)
}

var footerProjectLinksStyle = []ApplyProp{CssFlex(), Gap(2), Mt(1)}
