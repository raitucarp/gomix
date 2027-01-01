package scroll_area

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
)

// recipe is the scroll area's default look. Apps can extend it.
var recipe = ui.NewRecipe("scroll-area",
	ui.RecipeBase(
		ui.RootStyle(
			styles.Relative(), styles.ScrollbarGutterStable(), styles.RoundedMd(),
			styles.ScrollbarThumbColor(ui.TokenEdgeStrong),
			styles.FocusVisible(styles.OutlineColor(ui.TokenPaletteHalo)),
		),
	),

	ui.RecipeVariant(ui.KeyVariant, string(OnHover),
		ui.RootStyle(
			styles.ScrollbarColorTransparent(),
			styles.Hover(styles.ScrollbarThumbColor(ui.TokenEdgeStrong)),
			styles.FocusVisible(styles.ScrollbarThumbColor(ui.TokenEdgeStrong)),
		),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Always)),

	ui.RecipeVariant(ui.KeySize, string(SizeSm), ui.RootStyle(styles.ScrollbarThin())),
	ui.RecipeVariant(ui.KeySize, string(SizeMd), ui.RootStyle(styles.ScrollbarAuto())),

	ui.RecipeVariant(keyAxis, string(AxisVertical), ui.RootStyle(styles.OverflowYAuto(), styles.OverflowXHidden())),
	ui.RecipeVariant(keyAxis, string(AxisHorizontal),
		ui.RootStyle(styles.OverflowXAuto(), styles.OverflowYHidden()),
		ui.PartStyle(partContent, styles.WMax(), styles.MinWFull()),
	),
	ui.RecipeVariant(keyAxis, string(AxisBoth),
		ui.RootStyle(styles.OverflowAuto()),
		ui.PartStyle(partContent, styles.WMax(), styles.MinWFull()),
	),

	ui.RecipeDefault(ui.KeyVariant, string(OnHover)),
	ui.RecipeDefault(ui.KeySize, string(SizeSm)),
	ui.RecipeDefault(keyAxis, string(AxisVertical)),
)
