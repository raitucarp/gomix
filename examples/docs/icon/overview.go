package icon

import "strconv"

func init() {
	Register(DocumentationPage{
		Section: Icons,
		Order:   0,
		Slug:    "",
		Title:   "Icons",
		Summary: "Every icon of every set, as typed Go functions.",
		Content: overview,
	})
}

func overview() IsComponent {
	total := 0
	for _, set := range registeredSets {
		total += len(iconLists[set.Directory].icons)
	}
	return Content(
		Headline("Icons"),
		Lead(strconv.Itoa(len(registeredSets))+" open-source icon sets, "+strconv.Itoa(total)+" icons, each a Go function that returns an svg element."),

		Subheading("How icons work"),
		Paragraph("Each icon set is its own Go module under icons/, which embeds the set's SVG files, so an app compiles in only the sets it uses. Every icon is a function named after it, with the set's prefix: LuHouse in Lucide, FaSolidHouse in Font Awesome 6, PiHouseBold in Phosphor. The function returns an icon (the IsIcon interface of the icons module), and its Element method gives the svg element, ready to style and place like any other element."),
		Paragraph("Every call reads the SVG again and returns a new element, so styling one icon never changes another."),
		CodeListing(iconUsage),

		Subheading("Adding a set"),
		Paragraph("Add the set's module to your app:"),
		CodeListing(installCommand),
		Paragraph("Then add it to the -include option of your gomix alias line, and run go generate. Include icons too when your code names the icon type, IconsIsIcon, for example in a function that takes an icon:"),
		CodeListing(aliasLine),
		Paragraph("Icon functions already carry their set's prefix, so the alias file keeps their names. Two sets that declare the same name, such as Font Awesome 5 and 6, get long prefixed aliases for it: include one of them."),

		Subheading("Sets and their prefixes"),
		Paragraph("Each set's page has its module, its licence and a gallery of every icon with its Go name."),
		setGallery(),

		Subheading("Size and colour"),
		Paragraph("Most icons draw with currentColor, so they take the colour of the text around them: set TextColor with a token on the icon or on its parent, and the icon follows the palette and the colour scheme. Size them with W and H, which override the width and height the SVG files carry. Multicoloured sets, such as Flat Color Icons, keep their own colours."),
		Example("Sizes", iconSizes),
		Example("Colours from tokens and palettes", iconColours),

		Subheading("Accessible icons"),
		Paragraph("An icon next to a text label only decorates it: hide it from assistive technology with aria-hidden, so the label is read once. An icon that stands alone carries meaning: give it role img and an aria-label, or give the control around it an accessible name."),
		Example("A decorative icon beside its label", decorativeIcon),
		Example("An icon that carries meaning on its own", meaningfulIcon),

		Subheading("Replacing component glyphs"),
		Paragraph("Components draw small glyphs, such as the accordion's chevron, with Lucide icons. ReplaceGlyph swaps a glyph for an icon of any set, for every component in the app, so call it once at start-up rather than in a page:"),
		CodeListing(replaceGlyphs),
		Paragraph("The glyphs are GlyphChevronDown, GlyphChevronUp, GlyphChevronLeft, GlyphChevronRight, GlyphCheck, GlyphClose, GlyphMinus, GlyphPlus, GlyphDot, GlyphCalendar, GlyphEye, GlyphEyeOff, GlyphSearch, GlyphInfo, GlyphWarning, GlyphError, GlyphSuccess, GlyphCopy, GlyphMore, GlyphGrip, GlyphStar, GlyphUpload, GlyphMenu and GlyphSpinner."),

		Subheading("Licences"),
		Paragraph("The SVG files are the work of each set's authors and keep their upstream licences, which are not the gomix licence. Most ask only that you keep the licence text with the files; some, such as Font Awesome, Game-icons.net, IcoMoon, Typicons and Codicons, ask for visible credit. Each set's page says what its licence asks, and icons/<set>/LICENSE holds the full text."),
	)
}

func iconSizes() IsComponent {
	return Div(
		LuStar().Element().Style(W(4), H(4)),
		LuStar().Element().Style(W(6), H(6)),
		LuStar().Element().Style(W(10), H(10)),
		LuStar().Element().Style(W(16), H(16)),
	).Element().Style(CssFlex(), ItemsEnd(), Gap(4))
}

func iconColours() IsComponent {
	success := LuCircleCheck().Element().Style(W(8), H(8), TextColor(TokenPaletteInk))
	SetPalette(success, PaletteGreen)
	return Div(
		LuInfo().Element().Style(W(8), H(8), TextColor(TokenInkInfo)),
		LuTriangleAlert().Element().Style(W(8), H(8), TextColor(TokenInkWarning)),
		LuHeart().Element().Style(W(8), H(8), TextColor(TokenInkError)),
		success,
	).Element().Style(CssFlex(), ItemsCenter(), Gap(4))
}

func decorativeIcon() IsComponent {
	return Button(
		LuDownload().Element().Aria("hidden", "true").Style(W(4), H(4)),
		Text("Download the report"),
	).Element().Style(
		InlineFlex(), ItemsCenter(), Gap(2), Px(4), Py(2), RoundedMd(),
		BgColor(TokenPaletteFill), TextColor(TokenPaletteOnFill),
	)
}

func meaningfulIcon() IsComponent {
	return P(
		Text("Invoice 2041 "),
		LuCircleCheck().Element().Role("img").Aria("label", "paid").Style(W(5), H(5), TextColor(TokenInkSuccess)),
	).Element().Style(InlineFlex(), ItemsCenter(), Gap(2))
}
