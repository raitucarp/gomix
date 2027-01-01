package rating

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// The selectors that fill the stars. Items are the radios' labels, in
// order, so an item is filled when it or an item after it is checked, and,
// while the pointer is over an editable rating, when it or an item after it
// is under the pointer. The hover selectors are more specific than the
// checked ones, so the preview wins.
var (
	checkedOrBeforeChecked = styles.SelectorParam(":has(:checked), :has(~ * :checked)")
	inHoveredRating        = styles.SelectorParam(".gomix-rating:hover:not([data-readonly], [data-disabled]) *")
	hoveredOrBeforeHovered = styles.SelectorParam(".gomix-rating:hover:not([data-readonly], [data-disabled]) :hover, .gomix-rating:hover:not([data-readonly], [data-disabled]) :has(~ :hover)")
)

// recipe is the rating's default look.
var recipe = ui.NewRecipe("rating",
	ui.RecipeBase(
		ui.RootStyle(
			styles.InlineFlex(), styles.ItemsCenter(), styles.LeadingNone(),
			styles.Data(styles.SelectorParam("disabled"), styles.Opacity(value.Number(0.5))),
		),
		ui.PartStyle(partItem,
			styles.Relative(), styles.InlineFlex(), styles.FlexNone(), styles.CursorPointer(),
			styles.TextColor(ui.TokenSurfaceStrong), styles.TransitionColors(),
			styles.Not(styles.SelectorParam(":last-child, [data-half=start]"), styles.MeBy(value.Em(0.125))),
			styles.Is(checkedOrBeforeChecked, styles.TextColor(ui.TokenPaletteFill)),
			styles.Is(inHoveredRating, styles.TextColor(ui.TokenSurfaceStrong)),
			styles.Is(hoveredOrBeforeHovered, styles.TextColor(ui.TokenPaletteFill)),
			styles.Has(styles.SelectorParam(":focus-visible"), styles.OutlineSolid(), styles.Outline(value.Px(2.0)), styles.OutlineColor(ui.TokenPaletteHalo), styles.RoundedSm()),
			styles.Data(styles.SelectorParam("half"), styles.WBy(value.Em(0.5)), styles.OverflowHidden()),
			styles.In(styles.SelectorParam("[data-readonly], [data-disabled]"), styles.CursorDefault()),
		),
		ui.PartStyle(partInput, styles.SrOnly(), styles.OverflowHidden()), // SrOnly alone emits overflow:overflow
		ui.PartStyle(partIndicator,
			styles.FlexNone(), styles.FillCurrent(),
			styles.In(styles.SelectorParam("[data-half=end]"), styles.MsBy(value.Em(-0.5))),
		),
	),

	ui.RecipeVariant(ui.KeySize, string(SizeXs), ui.RootStyle(styles.TextSm())),
	ui.RecipeVariant(ui.KeySize, string(SizeSm), ui.RootStyle(styles.TextBase())),
	ui.RecipeVariant(ui.KeySize, string(SizeMd), ui.RootStyle(styles.TextXl())),
	ui.RecipeVariant(ui.KeySize, string(SizeLg), ui.RootStyle(styles.Text2xl())),

	ui.RecipeDefault(ui.KeySize, string(SizeMd)),
)
