package component

func init() {
	Register(ComponentPage{
		Name:        "Breadcrumb",
		Summary:     "The trail of links from the home page down to the current page.",
		AlsoKnownAs: []string{"Breadcrumbs", "Breadcrumb trail", "Breadcrumb (Open UI)"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicBreadcrumb),
			Demonstrate("Variants", breadcrumbVariants),
			Demonstrate("Sizes", breadcrumbSizes),
			Demonstrate("Custom separator", breadcrumbSeparator),
			Demonstrate("Long trails", longBreadcrumb),
			Demonstrate("Custom entries and palettes", breadcrumbEntries),
		},
		Parts: []AnatomyPart{
			Anatomy("Breadcrumb", "nav", "The navigation landmark, holding an ordered list of the links."),
			Anatomy("BreadcrumbLink", "a", "A link to a page above the current one."),
			Anatomy("BreadcrumbCurrentLink", "span", "The current page, marked with aria-current."),
			Anatomy("BreadcrumbEllipsis", "span", "Stands for links left out of a long trail."),
			Anatomy("BreadcrumbItem", "li", "Any other entry, such as a menu of sibling pages."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Tab", "Moves focus through the links."),
		},
		Accessibility: []string{
			"The trail is a navigation landmark labelled Breadcrumb, so readers can jump straight to it; Label renames it.",
			"The separators are drawn by the component and hidden from assistive technology, so only the pages are announced.",
			"The current page is marked with aria-current=page and is not a link.",
		},
	})
}

func basicBreadcrumb() IsComponent {
	return Breadcrumb(
		BreadcrumbLink("/", Text("Home")),
		BreadcrumbLink("/components", Text("Components")),
		BreadcrumbCurrentLink(Text("Breadcrumb")),
	)
}

func breadcrumbVariants() IsComponent {
	return Div(
		trail().VariantPlain(),
		trail().VariantUnderlined(),
	).Element().Style(CssGrid(), Gap(4))
}

func breadcrumbSizes() IsComponent {
	return Div(
		trail().SizeSmall(),
		trail().SizeMedium(),
		trail().SizeLarge(),
	).Element().Style(CssGrid(), Gap(4))
}

func breadcrumbSeparator() IsComponent {
	return Div(
		trail().Separator(Text("/")),
		trail().Separator(Text("·")),
		trail().Separator(Text("→")),
	).Element().Style(CssGrid(), Gap(4))
}

func longBreadcrumb() IsComponent {
	return Breadcrumb(
		BreadcrumbLink("/", Text("Home")),
		BreadcrumbLink("/shop", Text("Shop")),
		BreadcrumbLink("/shop/outdoor", Text("Outdoor")),
		BreadcrumbLink("/shop/outdoor/camping", Text("Camping")),
		BreadcrumbLink("/shop/outdoor/camping/tents", Text("Tents")),
		BreadcrumbCurrentLink(Text("Two-person tents")),
	).MaxItems(4)
}

func breadcrumbEntries() IsComponent {
	return Div(
		Breadcrumb(
			BreadcrumbLink("/", Text("Home")),
			BreadcrumbItem(Span(Text("Settings")).Element().Style(TextColor(TokenInkSoft))),
			BreadcrumbCurrentLink(Text("Notifications")),
		).PaletteBlue(),
		trail().VariantUnderlined().PaletteGreen(),
	).Element().Style(CssGrid(), Gap(4))
}

// trail is the breadcrumb the examples above restyle.
func trail() *BreadcrumbRootComponent {
	return Breadcrumb(
		BreadcrumbLink("/", Text("Home")),
		BreadcrumbLink("/docs", Text("Docs")),
		BreadcrumbCurrentLink(Text("Breadcrumb")),
	)
}
