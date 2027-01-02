package icon

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the icon's default look. Apps can extend it.
var recipe = ui.NewRecipe("icon",
	ui.RecipeBase(
		ui.RootStyle(
			styles.InlineBlock(), styles.FlexNone(), styles.AlignMiddle(),
			styles.Data(styles.SelectorParam("spin"), styles.MotionSafe(styles.AnimateSpin())),
		),
	),

	ui.RecipeVariant(ui.KeySize, string(SizeInherit), ui.RootStyle(styles.SizeBy(value.Em(1)))),
	ui.RecipeVariant(ui.KeySize, string(SizeXs), ui.RootStyle(styles.SizeBy(value.Rem(0.75)))),
	ui.RecipeVariant(ui.KeySize, string(SizeSm), ui.RootStyle(styles.SizeBy(value.Rem(1)))),
	ui.RecipeVariant(ui.KeySize, string(SizeMd), ui.RootStyle(styles.SizeBy(value.Rem(1.25)))),
	ui.RecipeVariant(ui.KeySize, string(SizeLg), ui.RootStyle(styles.SizeBy(value.Rem(1.5)))),
	ui.RecipeVariant(ui.KeySize, string(SizeXl), ui.RootStyle(styles.SizeBy(value.Rem(1.75)))),
	ui.RecipeVariant(ui.KeySize, string(Size2xl), ui.RootStyle(styles.SizeBy(value.Rem(2)))),

	ui.RecipeVariant(keyColor, string(ColorInherit), ui.RootStyle(styles.TextColor(value.Literal("inherit")))),
	ui.RecipeVariant(keyColor, string(ColorMuted), ui.RootStyle(styles.TextColor(ui.TokenInkSoft))),
	ui.RecipeVariant(keyColor, string(ColorSubtle), ui.RootStyle(styles.TextColor(ui.TokenInkFaint))),
	ui.RecipeVariant(keyColor, string(ColorPalette), ui.RootStyle(styles.TextColor(ui.TokenPaletteInk))),
	ui.RecipeVariant(keyColor, string(ColorError), ui.RootStyle(styles.TextColor(ui.TokenInkError))),
	ui.RecipeVariant(keyColor, string(ColorWarning), ui.RootStyle(styles.TextColor(ui.TokenInkWarning))),
	ui.RecipeVariant(keyColor, string(ColorSuccess), ui.RootStyle(styles.TextColor(ui.TokenInkSuccess))),
	ui.RecipeVariant(keyColor, string(ColorInfo), ui.RootStyle(styles.TextColor(ui.TokenInkInfo))),

	ui.RecipeVariant(keyRotate, string(Rotate90), ui.RootStyle(styles.Rotate(90))),
	ui.RecipeVariant(keyRotate, string(Rotate180), ui.RootStyle(styles.Rotate(180))),
	ui.RecipeVariant(keyRotate, string(Rotate270), ui.RootStyle(styles.Rotate(270))),

	ui.RecipeVariant(keyFlip, string(FlipHorizontal), ui.RootStyle(styles.Scale(value.Literal("-1 1")))),
	ui.RecipeVariant(keyFlip, string(FlipVertical), ui.RootStyle(styles.Scale(value.Literal("1 -1")))),
	ui.RecipeVariant(keyFlip, string(FlipBoth), ui.RootStyle(styles.Scale(value.Literal("-1 -1")))),

	// A page shows many icons, so the defaults are not written on each,
	// and the icon, which no script looks for, is found by its class.
	ui.RecipeImplicitDefault(ui.KeySize, string(SizeInherit)),
	ui.RecipeImplicitDefault(keyColor, string(ColorInherit)),
	ui.RecipeClassesOnly(),
)
