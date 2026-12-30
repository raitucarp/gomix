package guide

func init() {
	Register(DocumentationPage{
		Section: Guides,
		Order:   9,
		Slug:    "icons",
		Title:   "Icons",
		Summary: "Choose an icon set, add it to an app, and use its icons in buttons, links and text.",
		Content: iconsGuide,
	})
}

func iconsGuide() IsComponent {
	return Content(
		Headline("Icons"),
		Lead("Add an icon set, then use its icons as elements: sized with utilities, coloured by tokens, and labelled for assistive technology."),

		Subheading("Choose a set"),
		Paragraph("Every set is a separate module, so pick one or two that suit the interface rather than mixing many styles. Lucide, Tabler, Heroicons and Phosphor are broad outline sets for application interfaces; Simple Icons and Devicons hold brand and technology logos. Check the licence on the set's page: most ask only that you keep the licence text, but some, such as Font Awesome, ask for visible credit."),
		ExternalLink("Browse every icon set", string(Icons.Path)),

		Subheading("Add it to your app"),
		Paragraph("Get the module, add it to the -include option of your alias line, and generate the alias file:"),
		CodeListing(iconsInstallSnippet),
		CodeListing(iconsAliasSnippet),
		Paragraph("Each icon is then a function you call without a qualifier, such as LuSearch. A function that takes an icon should take the function itself, so each place it is drawn gets a fresh element:"),
		CodeListing(iconsParameterSnippet),

		Subheading("Icons in buttons and links"),
		Paragraph("When a control has a text label, the icon only decorates it: hide the icon with aria-hidden so the label is read once."),
		Example("A button with an icon and a label", labelledIconButton),
		Paragraph("A control that shows only an icon needs an accessible name of its own: put it in aria-label on the button or link, and still hide the icon."),
		Example("Icon-only buttons and a link", iconOnlyControls),

		Subheading("Size and colour"),
		Paragraph("Size icons with W and H. They draw with the current text colour, so colour them with TextColor and a token, or let them follow the text of their parent; palette tokens follow the palette of the nearest element that sets one."),
		Example("Status icons coloured by tokens", statusIcons),

		Subheading("Replace the glyphs components draw"),
		Paragraph("Components draw small glyphs, such as a select's chevron or a dialog's close button, with Lucide icons. To match another set, replace them once at start-up; every component in the app follows:"),
		CodeListing(iconsGlyphsSnippet),
	)
}

func labelledIconButton() IsComponent {
	return Button(
		LuDownload().Element().Aria("hidden", "true").Style(W(4), H(4)),
		Text("Download"),
	).Element().Style(
		InlineFlex(), ItemsCenter(), Gap(2), Px(4), Py(2), RoundedMd(),
		BgColor(TokenPaletteFill), TextColor(TokenPaletteOnFill),
	)
}

func iconOnlyControls() IsComponent {
	return Div(
		iconOnlyButton("Search", LuSearch),
		iconOnlyButton("Settings", LuSettings),
		A(LuExternalLink().Element().Aria("hidden", "true").Style(W(5), H(5))).
			Href("https://github.com/raitucarp/gomix").Element().
			Aria("label", "gomix on GitHub").
			Style(InlineFlex(), Px(2), Py(2), RoundedMd(), TextColor(TokenPaletteInk)),
	).Element().Style(CssFlex(), ItemsCenter(), Gap(2))
}

func iconOnlyButton(label string, icon func() IconsIsIcon) *HtmlElement {
	return Button(icon().Element().Aria("hidden", "true").Style(W(5), H(5))).Element().
		Aria("label", label).
		Style(InlineFlex(), Px(2), Py(2), RoundedMd(), Border(), BorderColor(TokenEdge), TextColor(TokenInk))
}

func statusIcons() IsComponent {
	return Div(
		LuCircleCheck().Element().Role("img").Aria("label", "passed").Style(W(6), H(6), TextColor(TokenInkSuccess)),
		LuTriangleAlert().Element().Role("img").Aria("label", "warning").Style(W(6), H(6), TextColor(TokenInkWarning)),
		LuInfo().Element().Role("img").Aria("label", "information").Style(W(6), H(6), TextColor(TokenInkInfo)),
		LuStar().Element().Aria("hidden", "true").Style(W(10), H(10), TextColor(TokenPaletteInk)),
	).Element().Style(CssFlex(), ItemsCenter(), Gap(4))
}
