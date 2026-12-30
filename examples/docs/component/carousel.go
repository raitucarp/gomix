package component

import "time"

func init() {
	Register(ComponentPage{
		Name:        "Carousel",
		Summary:     "A row of slides the reader moves through one at a time.",
		AlsoKnownAs: []string{"Slider", "Slideshow", "Carousel (Open UI)"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicCarousel),
			Demonstrate("Looping with autoplay", autoplayCarousel),
			Demonstrate("Several slides at once", multipleSlides),
			Demonstrate("Vertical", verticalCarousel),
			Demonstrate("Without indicators", plainCarousel),
		},
		Parts: []AnatomyPart{
			Anatomy("Carousel", "div", "The region holding the slides and the controls, with role region and a label."),
			Anatomy("Item group", "div", "The scroll-snap container of the slides."),
			Anatomy("CarouselItem", "div", "One slide, announced as slide 2 of 5."),
			Anatomy("Previous and next triggers", "button", "Move one page of slides back or forward."),
			Anatomy("Indicators", "button", "One per position the slides stop at; the current one is marked with aria-current."),
			Anatomy("Autoplay trigger", "button", "Pauses and resumes autoplay."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Tab", "Moves focus through the controls and into the slides."),
			Keystroke("Arrow Right, Arrow Left", "Scroll the slides when they have focus; Arrow Down and Arrow Up when vertical."),
			Keystroke("Enter, Space", "Activates the focused control."),
		},
		Accessibility: []string{
			"Follows the WAI-ARIA carousel pattern: a labelled region of slides, each a group described as a slide.",
			"Autoplay pauses while the pointer or focus is on the carousel, and its pause button comes first in the focus order.",
			"The slides scroll natively, so they can be swiped and scrolled without JavaScript; the controls appear once the script runs.",
			"For readers who prefer reduced motion, slides change without animation and autoplay does not start.",
		},
	})
}

func basicCarousel() IsComponent {
	return Carousel(
		CarouselPictureSlide("Harbour at dawn", PaletteBlue),
		CarouselPictureSlide("Market street", PaletteOrange),
		CarouselPictureSlide("Hill path", PaletteGreen),
		CarouselPictureSlide("Night ferry", PalettePurple),
	).Label("Holiday photos")
}

func autoplayCarousel() IsComponent {
	return Carousel(
		CarouselPictureSlide("Free delivery on every order", PaletteTeal),
		CarouselPictureSlide("New autumn collection", PaletteOrange),
		CarouselPictureSlide("Members save 10%", PalettePink),
	).Label("Offers").Loop().Autoplay(4 * time.Second)
}

func multipleSlides() IsComponent {
	return Carousel(
		CarouselPictureSlide("One", PaletteBlue),
		CarouselPictureSlide("Two", PaletteCyan),
		CarouselPictureSlide("Three", PaletteTeal),
		CarouselPictureSlide("Four", PaletteGreen),
		CarouselPictureSlide("Five", PaletteYellow),
		CarouselPictureSlide("Six", PaletteOrange),
	).Label("Products").SlidesPerPage(3).Spacing(4)
}

func verticalCarousel() IsComponent {
	return Carousel(
		CarouselPictureSlide("Step one: sign up", PaletteBlue),
		CarouselPictureSlide("Step two: add your team", PaletteGreen),
		CarouselPictureSlide("Step three: start a project", PalettePurple),
	).Label("Getting started").Vertical().PalettePurple().Component().H(72)
}

func plainCarousel() IsComponent {
	return Carousel(
		CarouselPictureSlide("Quote one", PaletteGray),
		CarouselPictureSlide("Quote two", PaletteGray),
		CarouselPictureSlide("Quote three", PaletteGray),
	).Label("Testimonials").HideIndicators().Loop()
}

// CarouselPictureSlide is a coloured slide with a caption, standing in
// for a picture.
func CarouselPictureSlide(caption string, palette Palette) *CarouselItemComponent {
	return CarouselItem(
		ThemeScope(
			Center(StyledText(Text(caption)).SizeLg().WeightSemibold()).Component().
				MinH(48).HFull().RoundedLg().BgColor(TokenPaletteSurfaceSoft).TextColor(TokenPaletteInk),
		).Palette(palette).Transparent().Component().HFull(),
	)
}
