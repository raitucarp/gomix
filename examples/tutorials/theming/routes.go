package theming

// Routes are the app's web parameters: its theme and its page.
func Routes() []AppParam {
	return []AppParam{
		appTheme(),
		TitleTemplate("{title} | Tide"),
		PageAt("/", PageTitle("Theme"), PageComponent(home)),
	}
}
