package addon

// The parts of the font catalogue.
const (
	catalogueNavigationPart = "navigation"
	catalogueLink           = "link"
	catalogueHeading        = "heading"
	catalogueCell           = "cell"
	catalogueName           = "name"
)

// catalogueRecipe styles the catalogue's tables and navigation: one CSS
// rule per part, however many families a page lists.
var catalogueRecipe = NewRecipe("addon-font-catalogue",
	RecipeBase(
		RootStyle(WFull(), Mb(8)),
		PartStyle(catalogueNavigationPart, CssFlex(), FlexWrap(), Gap(4), Mb(6), TextSm()),
		PartStyle(catalogueLink, TextColor(TokenPaletteFg), FontMedium()),
		PartStyle(catalogueHeading, Px(3), Py(2), TextXs(), Uppercase(), TrackingWide(), TextColor(TokenFgMuted), TextLeft()),
		PartStyle(catalogueCell, Px(3), Py(2), TextSm(), BorderT(), BorderColor(TokenBorder)),
		PartStyle(catalogueName, Px(3), Py(2), TextXs(), FontMono(), BorderT(), BorderColor(TokenBorder)),
	),
)
