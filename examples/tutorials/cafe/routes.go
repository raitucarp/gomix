package cafe

// Routes are the site's web parameters. SiteLanguages serves every page in
// each language, the default at its own path and the others under their
// tag, and tells search engines where each version is; Sitemap lists them
// all, at the SiteAddress.
func Routes() []AppParam {
	return []AppParam{
		SiteAddress("https://warung-pagi.example"),
		SiteLanguages(languages...),
		Sitemap(),
		TitleTemplate("{title} | Warung Pagi"),
		Layout(layout()),
		WebAddons(Use()),
		PageAt(homePath, PageTitle("Warung Pagi"), PageComponent(homePage)),
		PageAt(menuPath, PageTitle("Menu"), PageComponent(menuPage)),
	}
}
