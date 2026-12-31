package site

// packageDocumentationAddress is gomix's page on the Go package site.
const packageDocumentationAddress = "https://pkg.go.dev/github.com/raitucarp/gomix"

// footerProjectLinks are the project's places outside the site, as icon
// buttons named for screen readers: the source, the Go package
// documentation and the issue tracker, then the site's feed.
func footerProjectLinks() IsComponent {
	return Div(
		IconButton("gomix on GitHub", Icon(LuGithub())).VariantOutline().SizeSm().AsLink(sourceAddress),
		IconButton("gomix on the Go package site", Icon(LuPackage())).VariantOutline().SizeSm().AsLink(packageDocumentationAddress),
		IconButton("Report an issue", Icon(LuBug())).VariantOutline().SizeSm().AsLink(sourceAddress+"/issues"),
		IconButton("Feed of guides and tutorials", Icon(LuRss())).VariantOutline().SizeSm().AsLink(string(feedAddress)),
	).Element().Style(footerProjectLinksStyle...)
}

var footerProjectLinksStyle = []ApplyProp{CssFlex(), Gap(2), Mt(1)}
