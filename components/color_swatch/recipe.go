package color_swatch

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the colour swatch's default look. The element's text colour is
// the swatch colour, which a pseudo-element paints over the checkerboard.
var recipe = ui.NewRecipe("color-swatch",
	ui.RecipeBase(
		// A swatch's colour is its meaning: forced-colours mode keeps it, framed.
		ui.RootStyle(ui.ForcedColorsKeep(styles.OutlineSolid(), ui.OutlineWidth(1), styles.OutlineColor(value.SystemCanvasText))),
		ui.RootStyle(
			styles.Relative(), styles.InlineBlock(), styles.FlexNone(), styles.OverflowHidden(), styles.AlignMiddle(),
			styles.Bg(checkerboard), styles.BgSize(checkerboardTile),
			styles.After(
				styles.Content(value.Literal(`""`)), styles.Absolute(), styles.Inset(0), styles.BgCurrent(),
				styles.Shadow(hairline),
			),
		),
	),

	ui.RecipeVariant(ui.KeySize, string(Size2xs), ui.RootStyle(styles.W(3), styles.H(3))),
	ui.RecipeVariant(ui.KeySize, string(SizeXs), ui.RootStyle(styles.W(4), styles.H(4))),
	ui.RecipeVariant(ui.KeySize, string(SizeSm), ui.RootStyle(styles.W(5), styles.H(5))),
	ui.RecipeVariant(ui.KeySize, string(SizeMd), ui.RootStyle(styles.W(6), styles.H(6))),
	ui.RecipeVariant(ui.KeySize, string(SizeLg), ui.RootStyle(styles.W(8), styles.H(8))),
	ui.RecipeVariant(ui.KeySize, string(SizeXl), ui.RootStyle(styles.W(10), styles.H(10))),
	ui.RecipeVariant(ui.KeySize, string(Size2xl), ui.RootStyle(styles.W(12), styles.H(12))),

	ui.RecipeVariant(keyShape, string(Square), ui.RootStyle(styles.RoundedNone(), styles.After(styles.RoundedNone()))),
	ui.RecipeVariant(keyShape, string(Rounded), ui.RootStyle(styles.RoundedSm(), styles.After(styles.RoundedSm()))),
	ui.RecipeVariant(keyShape, string(Circle), ui.RootStyle(append(circle, styles.After(circle...))...)),

	ui.RecipeDefault(ui.KeySize, string(SizeMd)),
	ui.RecipeDefault(keyShape, string(Rounded)),
)
