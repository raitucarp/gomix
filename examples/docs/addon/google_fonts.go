package addon

import (
	"strconv"
	"strings"
)

func init() {
	Register(DocumentationPage{
		Section: Addons,
		Order:   4,
		Slug:    "google-fonts",
		Title:   "Google Fonts",
		Summary: "Load any Google Fonts family and apply it as a style.",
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
		Note("A link loads one style. Weight wins over Bold, and Bold over Italic; BoldItalic currently loads the bold style only."),
		Subheading("Apply"),
		Paragraph("Each family's style is named GoogleFont and the family, such as GoogleFontLora. It sets font-family to the family's name alone, with no fallback; the fonts guide shows how to add one through the theme."),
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
		Paragraph("CSS reads a family name without quotes only if no word in it starts with a digit. The style functions write names without quotes, so for these "+strconv.Itoa(len(unquotableFamilies()))+" families the browser drops the declaration; use a theme font variable with the name quoted instead, as the fonts guide shows:"),
		Paragraph(strings.Join(unquotableFamilies(), ", ")+"."),
		pageLinks(pageLink{"Guide: fonts", "/guides/fonts"}),
	)
}

// googleFontOptions lists the loader's methods.
func googleFontOptions() *HtmlElement {
	return DataTable(
		[]string{"Method", "What it does"},
		[]string{"Bold, Italic, BoldItalic", "load the bold or italic style instead of the regular one"},
		[]string{"Weight", "load one weight, such as 300 or 700"},
		[]string{"DisplaySwap, DisplayAuto, DisplayBlock, DisplayOptional", "set font-display: how text shows while the font downloads"},
		[]string{"Subset", "limit the download to scripts, such as latin or cyrillic"},
		[]string{"Text", "limit the download to the given characters"},
		[]string{"Install", "link the stylesheet on every page"},
		[]string{"Link", "the stylesheet's address, for a link element of your own"},
		[]string{"FamilyName", "the family's name, as CSS uses it"},
	)
}
