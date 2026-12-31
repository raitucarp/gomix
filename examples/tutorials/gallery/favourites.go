package gallery

// favouritesCarousel shows the favourite posters one at a time. The
// carousel is a row of slides that scroll and snap; its buttons and dots
// move between them, and the arrow keys do too once a slide has focus.
// Label names the carousel for screen readers.
func favouritesCarousel() IsComponent {
	slides := make([]*CarouselItemComponent, 0, len(favourites))
	for _, slug := range favourites {
		poster, found := posterNamed(slug)
		if !found {
			continue
		}
		slides = append(slides, CarouselItem(favouriteSlide(poster)))
	}
	return Carousel(slides...).Label("Favourite posters")
}

// favouriteSlide is a poster beside its title and place.
func favouriteSlide(poster Poster) IsComponent {
	return SimpleGrid(
		poster.Picture().ShapeRounded(),
		Stack(
			Badge(Text("Favourite")).PaletteTeal(),
			Heading(Text(poster.Title)).Size3xl(),
			StyledText(Text(poster.Place)).ToneMuted(),
		).Gap(3).JustifyCenter().AlignStart(),
	).Columns(2).Gap(8)
}
