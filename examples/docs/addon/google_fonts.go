package addon

import "strconv"

func init() {
	Register(DocumentationPage{
		Section: Addons,
		Order:   4,
		Slug:    "google-fonts",
		Title:   "Google Fonts",
		Summary: "Load any Google Fonts family and apply it as a style.",
		Icon:    AddonIcon("google-fonts"),
		Content: googleFontsPage,
	})
}

func googleFontsPage() IsComponent {
	return Content(
		Headline("Google Fonts"),
		Lead("The google-fonts addon knows every Google Fonts family by name. For each it has a loader, which builds the stylesheet address, and a style, which sets an element's font family."),
		Subheading("Install"),
		Paragraph("Each family has a loader named UseGoogleFont and the family, such as UseGoogleFontInter. Its methods choose what to download; Install links the stylesheet on every page."),
		CodeListing(fontsInstallSnippet),
		googleFontOptions(),
		Note("A link loads one style. Weight wins over Bold; Italic combines with either, so Weight(300).Italic() loads the light italic and BoldItalic the bold italic."),
		Subheading("Apply"),
		Paragraph("Each family's style is named GoogleFont and the family, such as GoogleFontLora. It sets font-family to the family's name, quoted, with no fallback; the fonts guide shows how to add one through the theme."),
		Example("Load a font on one page and apply it", loraHeading),
		Paragraph("Text limits the download to the characters you name, which suits a logo or a row of figures:"),
		Example("A weight, for a few characters", monoWeight),
		Paragraph("Both examples load their font with a link element in the page's content, so only this page downloads it. Install would add it to every page."),
		Subheading("Specimens"),
		Paragraph("A range of families, each loaded on this page alone:"),
		specimenGallery(),
		Subheading("Catalogue"),
		Paragraph("The addon has "+strconv.Itoa(len(fontCatalogue))+" families. The catalogue lists each with its style and loader, by first letter:"),
		catalogueNavigation(),
		Paragraph("Every style quotes the family's name, so families with a word that starts with a digit, which CSS reads only in quotes, work like any other:"),
		Example("A family whose name has a digit", digitFamily),
		pageLinks(pageLink{"Guide: fonts", "/guides/fonts"}),
	)
}

// googleFontOptions lists the loader's methods.
func googleFontOptions() *HtmlElement {
	return DataTable(
		[]string{"Method", "What it does"},
		[]string{"Bold, Italic, BoldItalic", "load the bold, italic or bold italic style instead of the regular one"},
		[]string{"Weight", "load one weight, such as 300 or 700; with Italic, its italic"},
		[]string{"Display, DisplaySwap, DisplayAuto, DisplayBlock, DisplayFallback, DisplayOptional", "set font-display, how text shows while the font downloads; Display takes a GoogleFontDisplay value"},
		[]string{"Subset", "limit the download to scripts, such as latin or cyrillic"},
		[]string{"Text", "limit the download to the given characters"},
		[]string{"Install", "link the stylesheet on every page"},
		[]string{"Link", "the stylesheet's address, for a link element of your own"},
		[]string{"FamilyName", "the family's name, as CSS uses it"},
	)
}
