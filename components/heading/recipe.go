package heading

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
)

// recipe is the heading's default look: semibold, in the theme's
// foreground colour, tightening its letters as it grows.
var recipe = ui.NewRecipe("heading",
	ui.RecipeBase(
		ui.RootStyle(styles.M(0), styles.TextColor(ui.TokenInk), styles.Data(styles.SelectorParam("truncate"), styles.Truncate())),
	),

	ui.RecipeVariant(ui.KeySize, string(SizeXs), ui.RootStyle(styles.TextXs())),
	ui.RecipeVariant(ui.KeySize, string(SizeSm), ui.RootStyle(styles.TextSm())),
	ui.RecipeVariant(ui.KeySize, string(SizeMd), ui.RootStyle(styles.TextBase())),
	ui.RecipeVariant(ui.KeySize, string(SizeLg), ui.RootStyle(styles.TextLg())),
	ui.RecipeVariant(ui.KeySize, string(SizeXl), ui.RootStyle(styles.TextXl())),
	ui.RecipeVariant(ui.KeySize, string(Size2xl), ui.RootStyle(styles.Text2xl())),
	ui.RecipeVariant(ui.KeySize, string(Size3xl), ui.RootStyle(styles.Text3xl(), styles.TrackingTight())),
	ui.RecipeVariant(ui.KeySize, string(Size4xl), ui.RootStyle(styles.Text4xl(), styles.TrackingTight())),
	ui.RecipeVariant(ui.KeySize, string(Size5xl), ui.RootStyle(styles.Text5xl(), styles.TrackingTight())),
	ui.RecipeVariant(ui.KeySize, string(Size6xl), ui.RootStyle(styles.Text6xl(), styles.TrackingTighter())),
	ui.RecipeVariant(ui.KeySize, string(Size7xl), ui.RootStyle(styles.Text7xl(), styles.TrackingTighter())),

	ui.RecipeVariant(keyWeight, string(WeightNormal), ui.RootStyle(styles.FontNormal())),
	ui.RecipeVariant(keyWeight, string(WeightMedium), ui.RootStyle(styles.FontMedium())),
	ui.RecipeVariant(keyWeight, string(WeightSemibold), ui.RootStyle(styles.FontSemibold())),
	ui.RecipeVariant(keyWeight, string(WeightBold), ui.RootStyle(styles.FontBold())),
	ui.RecipeVariant(keyWeight, string(WeightExtrabold), ui.RootStyle(styles.FontExtraBold())),

	ui.RecipeDefault(ui.KeySize, string(SizeXl)),
	ui.RecipeDefault(keyWeight, string(WeightSemibold)),
)
