package icon

// galleryCell is the gallery part that holds one icon and its name.
const galleryCell = "cell"

// galleryRecipe styles the icon galleries. A gallery repeats its cell
// thousands of times, so its styles are a recipe, included in the page's
// CSS once, rather than utility styles on every cell.
var galleryRecipe = NewRecipe("icons",
	RecipeBase(
		RootStyle(ListNone(), CssFlex(), FlexWrap(), Gap(2), Mb(8)),
		PartStyle(galleryCell,
			CssFlex(), FlexCol(), ItemsCenter(), Gap(2), W(32), Px(2), Py(3),
			RoundedMd(), Border(), BorderColor(TokenEdgeFaint), TextColor(TokenInk),
			FontMono(), TextXs(), TextCenter(), BreakAll(),
		),
	),
)

// The styles of the links between the pages of a split gallery.
var (
	partListStyle = []ApplyProp{ListNone(), CssFlex(), FlexWrap(), Gap(2), Mb(6)}
	partLinkStyle = []ApplyProp{
		TextSm(), Px(3), Py(1), RoundedMd(), BgColor(TokenSurfaceTint), TextColor(TokenInk),
		NoUnderline(), Hover(BgColor(TokenSurfaceStrong)),
	}
)
