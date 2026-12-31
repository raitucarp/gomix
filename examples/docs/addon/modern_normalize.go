package addon

func init() {
	Register(DocumentationPage{
		Section: Addons,
		Order:   5,
		Slug:    "modern-normalize",
		Title:   "modern-normalize",
		Summary: "Even out browser defaults in the lowest cascade layer.",
		Icon:    AddonIcon("modern-normalize"),
		Content: modernNormalizePage,
	})
}

func modernNormalizePage() IsComponent {
	return Content(
		Headline("modern-normalize"),
		Lead("modern-normalize evens out the differences between browsers' default styles, so a page starts from the same place in every browser."),
		Paragraph("It is a normalize stylesheet, not a full reset: it keeps useful defaults and fixes the inconsistent ones. Among other things it:"),
		Bullets(
			"sets box-sizing to border-box on every element, so padding and borders sit inside an element's width;",
			"uses the system font stack and a consistent line height;",
			"removes the body's margin;",
			"makes form controls inherit the page's font;",
			"fixes the size of sub, sup and small text and the display of a few elements in older browsers.",
		),
		Subheading("Install"),
		CodeListing(normalizeInstallSnippet),
		Paragraph("ModernNormalizeAddon takes no arguments and records ModernNormalizeAddonName on the app, for app.IsAddonActivated."),
		Paragraph("This site installs it for every page, alongside the components' Alpine.js."),
		Subheading("How gomix loads it"),
		Paragraph("ModernNormalizeAddon adds the stylesheet with ResetStylesheets. Reset stylesheets are not linked like other stylesheets: each page's CSS starts by declaring gomix's cascade layers and imports them into the first one, the reset layer."),
		CodeListing(normalizeLayersSnippet),
		Paragraph("Rules in an earlier layer lose to rules in later layers and to unlayered rules. So the reset comes first, then the theme's tokens, then component recipes, and utility styles, which are unlayered, override all of them, whatever the order or specificity of the reset's selectors."),
		Subheading("Another reset"),
		Paragraph("To use a different reset stylesheet, or one you host, pass its address to ResetStylesheets; it lands in the same layer."),
		CodeListing(normalizeOwnSnippet),
		Note("The addon loads modern-normalize 3.0.1 from jsDelivr. The release is pinned, so pages do not change when a new one comes out."),
		ExternalLink("modern-normalize on GitHub", "https://github.com/sindresorhus/modern-normalize"),
	)
}
