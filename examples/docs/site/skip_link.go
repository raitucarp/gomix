package site

// skipLink lets keyboard readers jump past the navigation to the page.
func skipLink() IsComponent {
	return SkipNav(Text("Skip to the content")).Target(mainContentId)
}
