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
		slide("Harbour at dawn", PaletteBlue),
		slide("Market street", PaletteOrange),
		slide("Hill path", PaletteGreen),
		slide("Night ferry", PalettePurple),
	).Label("Holiday photos")
}

func autoplayCarousel() IsComponent {
	return Carousel(
		slide("Free delivery on every order", PaletteTeal),
		slide("New autumn collection", PaletteOrange),
		slide("Members save 10%", PalettePink),
	).Label("Offers").Loop().Autoplay(4 * time.Second)
}

func multipleSlides() IsComponent {
	return Carousel(
		slide("One", PaletteBlue),
		slide("Two", PaletteCyan),
		slide("Three", PaletteTeal),
		slide("Four", PaletteGreen),
		slide("Five", PaletteYellow),
		slide("Six", PaletteOrange),
	).Label("Products").SlidesPerPage(3).Spacing(4)
}

func verticalCarousel() IsComponent {
	return Carousel(
		slide("Step one: sign up", PaletteBlue),
		slide("Step two: add your team", PaletteGreen),
		slide("Step three: start a project", PalettePurple),
	).Label("Getting started").Vertical().PalettePurple().Element().Style(H(72))
}

func plainCarousel() IsComponent {
	return Carousel(
		slide("Quote one", PaletteGray),
		slide("Quote two", PaletteGray),
		slide("Quote three", PaletteGray),
	).Label("Testimonials").HideIndicators().Loop()
}

// slide is a coloured slide with a caption, standing in for a picture.
func slide(caption string, palette Palette) *CarouselItemComponent {
	panel := Div(Text(caption)).Element().Style(
		CssFlex(), ItemsCenter(), JustifyCenter(), MinH(48), HFull(), RoundedLg(),
		BgColor(TokenPaletteSurfaceSoft), TextColor(TokenPaletteInk), TextLg(), FontSemibold(),
	)
	SetPalette(panel, palette)
	return CarouselItem(panel)
}
