package component

func init() {
	Register(ComponentPage{
		Name:        "Testimonial",
		Summary:     "What a customer says about a product, and who said it.",
		AlsoKnownAs: []string{"Review", "Quote card", "Social proof"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicTestimonial),
			Demonstrate("Variants", testimonialVariants),
			Demonstrate("A wall of testimonials", testimonialWall),
		},
		Parts: []AnatomyPart{
			Anatomy("Testimonial", "figure", "Holds the quote and who said it."),
			Anatomy("TestimonialQuote", "blockquote", "What the person said."),
			Anatomy("TestimonialAuthor", "figcaption", "The person's avatar, then their name and role."),
			Anatomy("TestimonialName", "cite", "The person's name."),
			Anatomy("TestimonialRole", "span", "What they do, and where."),
		},
		Accessibility: []string{
			"The quote and its author are a figure and its caption, so assistive technology reads who said it with what was said.",
			"An avatar is labelled with the person's name; an avatar without a name is hidden from assistive technology.",
		},
	})
}

func basicTestimonial() IsComponent {
	return Testimonial(
		TestimonialQuote(Text("Tidewater gave our team its Mondays back. We plan in ten minutes what used to take an hour.")),
		TestimonialAuthor(
			Avatar("Ada Lovelace").Image("https://picsum.photos/id/64/128/128"),
			TestimonialName(Text("Ada Lovelace")),
			TestimonialRole(Text("Head of engineering, Analytical Engines")),
		),
	)
}

func testimonialVariants() IsComponent {
	return SimpleGrid(
		HarbourTestimonial().VariantOutline(),
		HarbourTestimonial().VariantSubtle(),
		HarbourTestimonial().VariantPlain(),
	).Columns(3).Gap(4)
}

// HarbourTestimonial is the testimonial the variants example shows in
// each look.
func HarbourTestimonial() *TestimonialRootComponent {
	return Testimonial(
		TestimonialQuote(Text("I book the morning ferry on the way to the pier.")),
		TestimonialAuthor(TestimonialName(Text("Grace Hopper")), TestimonialRole(Text("Commuter"))),
	)
}

func testimonialWall() IsComponent {
	return SimpleGrid(
		Testimonial(
			TestimonialQuote(Text("The only planner my whole family agreed on.")),
			TestimonialAuthor(Avatar("Alan Turing").PaletteFromName(), TestimonialName(Text("Alan Turing")), TestimonialRole(Text("Father of three"))),
		),
		Testimonial(
			Rating().DefaultValue(5).ReadOnly(),
			TestimonialQuote(Text("Offline mode saved my week at sea.")),
			TestimonialAuthor(Avatar("Katherine Johnson").PaletteFromName(), TestimonialName(Text("Katherine Johnson")), TestimonialRole(Text("Navigator"))),
		),
		Testimonial(
			TestimonialQuote(Text("Shared projects replaced three other tools for us.")),
			TestimonialAuthor(Avatar("Edsger Dijkstra").PaletteFromName(), TestimonialName(Text("Edsger Dijkstra")), TestimonialRole(Text("Team lead, Shortest Path"))),
		),
	).Columns(3).Gap(4)
}
