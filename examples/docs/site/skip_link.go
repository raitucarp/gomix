package site

// skipLink lets keyboard readers jump past the navigation to the page.
func skipLink() IsComponent {
	return SkipNav(Translation(SiteMessages.SkipToTheContent())).Target(mainContentId)
}
