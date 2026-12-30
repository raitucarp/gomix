package addon

// The parts of the font catalogue.
const (
	catalogueNavigationPart = "navigation"
	catalogueLink           = "link"
	catalogueCard           = "card"
	catalogueFamily         = "family"
	catalogueSample         = "sample"
	catalogueName           = "name"
)

// catalogueRecipe styles the catalogue's cards and navigation: one CSS
// rule per part, however many families a page lists.
var catalogueRecipe = NewRecipe("addon-font-catalogue",
	RecipeBase(
		RootStyle(CssGrid(), GridColsAutoFit(Rem(15)), Gap(3), Mb(8)),
		PartStyle(catalogueNavigationPart, CssFlex(), FlexWrap(), Gap(4), Mb(6), TextSm()),
		PartStyle(catalogueLink, TextColor(TokenPaletteInk), FontMedium()),
		PartStyle(catalogueCard,
			CssFlex(), FlexCol(), Gap(1), Px(4), Py(3), RoundedXl(), Border(), BorderColor(TokenEdgeFaint), BgColor(TokenSurfaceCard),
		),
		PartStyle(catalogueFamily, TextSm(), FontSemibold(), TextColor(TokenInk)),
		PartStyle(catalogueSample, Mb(1), Text2xl(), LeadingNone(), Py(1), TextColor(TokenInk), Truncate()),
		PartStyle(catalogueName, TextXs(), FontMono(), TextColor(TokenInkSoft), WrapBreakWord()),
	),
)
