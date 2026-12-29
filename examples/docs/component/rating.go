package component

func init() {
	Register(ComponentPage{
		Name:        "Rating",
		Summary:     "A row of stars for giving or showing a score, in whole or half stars.",
		AlsoKnownAs: []string{"Star rating", "Rating group"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicRating),
			Demonstrate("Half stars", halfStarRating),
			Demonstrate("Read only", readOnlyRating),
			Demonstrate("More stars", tenStarRating),
			Demonstrate("Sizes", ratingSizes),
			Demonstrate("Colours", ratingPalettes),
			Demonstrate("Disabled", disabledRating),
		},
		Parts: []AnatomyPart{
			Anatomy("Rating", "div", "The radio group of stars, named by Label."),
			Anatomy("Item", "label", "One star, or each half of a star with AllowHalf."),
			Anatomy("Input", "input", "A visually hidden radio button carrying the score of its star."),
			Anatomy("Indicator", "svg", "The star drawn for the item, filled up to the chosen or hovered score."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Tab", "Moves focus to the chosen star, or the first one."),
			Keystroke("Arrow Right, Arrow Up", "Chooses the next score."),
			Keystroke("Arrow Left, Arrow Down", "Chooses the previous score."),
		},
		Accessibility: []string{
			"The stars are native radio buttons in one group, so the browser provides the keyboard and the score submits without JavaScript.",
			"Each radio is labelled with its score, such as \"3 stars\" or \"2.5 stars\".",
			"Filling and hovering are pure CSS: the component needs no script at all.",
			"A read-only rating keeps its radios out of reach and submits its score from a hidden input.",
		},
	})
}

func basicRating() IsComponent {
	return Rating().Name("score").Label("Your rating").DefaultValue(3)
}

func halfStarRating() IsComponent {
	return Rating().Name("score").Label("Your rating").AllowHalf().DefaultValue(3.5)
}

func readOnlyRating() IsComponent {
	return Div(
		Rating().Label("Average rating").AllowHalf().DefaultValue(4.5).ReadOnly().SizeSmall(),
		Span(Text("4.5 out of 5, from 1,284 reviews")),
	).Element().Style(CssFlex(), ItemsCenter(), Gap(3), TextSm())
}

func tenStarRating() IsComponent {
	return Rating().Name("difficulty").Label("Difficulty").Count(10).DefaultValue(7)
}

func ratingSizes() IsComponent {
	return Div(
		Rating().Label("Extra small").DefaultValue(4).SizeExtraSmall(),
		Rating().Label("Small").DefaultValue(4).SizeSmall(),
		Rating().Label("Medium").DefaultValue(4).SizeMedium(),
		Rating().Label("Large").DefaultValue(4).SizeLarge(),
	).Element().Style(CssGrid(), Gap(3))
}

func ratingPalettes() IsComponent {
	return Div(
		Rating().Label("Orange").DefaultValue(4),
		Rating().Label("Red").DefaultValue(4).PaletteRed(),
		Rating().Label("Teal").DefaultValue(4).PaletteTeal(),
		Rating().Label("Purple").DefaultValue(4).PalettePurple(),
	).Element().Style(CssGrid(), Gap(3))
}

func disabledRating() IsComponent {
	return Rating().Label("Rating").DefaultValue(2).Disabled()
}
