package landing

// Hero is the top of the page: what the product is, in one sentence, and
// the two things a visitor can do next.
func Hero() IsComponent {
	return Section(
		P(Text("Plan your week")).Element().Style(eyebrowStyle...),
		H1(Text("Every task in one calm place")).Element().Style(heroTitle...),
		P(Text("Tidewater gathers your tasks, notes and deadlines into a single list, ordered by what matters today.")).Element().Style(heroText...),
		Div(
			A(Text("Start for free")).Href("#pricing").Element().Style(primaryLink...),
			A(Text("See the features")).Href("#features").Element().Style(secondaryLink...),
		).Element().Style(actionsStyle...),
	).Element().Style(sectionStyle...)
}
