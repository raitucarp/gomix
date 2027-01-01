// Package testimonial renders what a customer says about a product: the
// quote, and who said it.
//
// It is a figure: the quote is a blockquote, and the caption holds the
// person's avatar, name and role. Several sit side by side in a Grid.
//
//	Testimonial(
//		TestimonialQuote(Text("Tidewater gave our team its Mondays back.")),
//		TestimonialAuthor(
//			Avatar("Ada Lovelace"),
//			TestimonialName(Text("Ada Lovelace")),
//			TestimonialRole(Text("Head of engineering, Analytical Engines")),
//		),
//	).VariantSubtle()
package testimonial

//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
