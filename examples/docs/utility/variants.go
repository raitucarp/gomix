package utility

func init() {
	Register(DocumentationPage{
		Section: Styles,
		Order:   2,
		Slug:    "variants",
		Title:   "Variants",
		Summary: "Hover, focus, breakpoints, dark mode and every other state a utility can wait for.",
		Content: variantsPage,
	})
}

func variantsPage() IsComponent {
	return Content(
		Headline("Variants"),
		Lead("A variant wraps utilities that apply only in some state: on hover, from a screen width up, in dark mode, or when a parent or a sibling is in a state of its own."),
		Paragraph("A variant wraps utilities that apply only in some state: Hover(BgColor(TokenSurfaceTint)) changes the background while the pointer is over the element. Variants take any number of utilities and nest, so Md(Hover(...)) applies on hover on wide screens only, and Dark(Hover(...)) on hover in dark mode."),
		Example("Hover, focus, active and disabled", stateVariants),
		Paragraph("Breakpoints apply from a width up: Sm from 40rem, Md from 48rem, Lg from 64rem, Xl from 80rem and TwoXl from 96rem. Design for narrow screens first, then add what changes as the screen widens. MaxSm, MaxMd and the other Max variants apply below a width instead; Min and Max with a SelectorParam take a width of your own."),
		Example("A row that becomes three columns from Md", responsiveRow),
		Paragraph("Dark applies when the reader's system prefers a dark colour scheme. The theme's tokens switch by themselves, so a style written in tokens needs no Dark; Dark is for colours chosen directly, such as a step of a colour scale."),
		Example("Dark mode for a colour scale", darkModeVariant),
		Paragraph("Some variants take an argument, given with SelectorParam: Has, Not, Is and In take a selector, Nth a formula, Aria and CssData an attribute, Supports a condition. CssGroup styles an element by the state of an ancestor with the class group, and Peer by the state of an earlier sibling with the class peer."),
		Example("Styling children by their parent's state", groupVariant),
		Example("Structure and attributes", structuralVariants),
		Paragraph("Pseudo-element variants style a part of an element that is not in the markup: Before and After with Content, Placeholder, Selection, Marker for list bullets, File for a file input's button and Backdrop for a dialog's backdrop."),
		Example("Placeholder and selection", pseudoElementVariants),
		variantFamilies(),
	)
}
