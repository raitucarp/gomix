package gallery

// home is the shop's one page: the favourites, then every poster.
func home(page *Page) IsComponent {
	return Stack(
		favouritesCarousel(),
		Heading(Text("All posters")).Size2xl(),
		posterGrid(),
	).Gap(10)
}
