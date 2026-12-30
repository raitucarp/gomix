package component

func init() {
	Register(ComponentPage{
		Name:        "Em",
		Summary:     "Stressed emphasis, which changes how a sentence is read.",
		AlsoKnownAs: []string{"Emphasis", "Italic"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicEm),
			Demonstrate("Changing the meaning", emChangingMeaning),
		},
		Parts: []AnatomyPart{
			Anatomy("Em", "em", "The emphasised words."),
		},
		Accessibility: []string{
			"Em is the native em element, for stress that changes the meaning of a sentence; for text that only looks different, style a span instead.",
		},
	})
}

func basicEm() IsComponent {
	return StyledText(Text("Recipes are compiled "), Em(Text("once")), Text(" per page, however many components use them."))
}

func emChangingMeaning() IsComponent {
	return Div(
		StyledText(Em(Text("Static")), Text(" pages need no server.")),
		StyledText(Text("Static pages need "), Em(Text("no")), Text(" server.")),
		StyledText(Text("Static pages need no "), Em(Text("server")), Text(".")),
	).Element().Style(CssGrid(), Gap(2))
}
