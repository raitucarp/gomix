package text

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
)

// recipe is the text's default look. A text sets no size, weight or colour
// of its own until an option chooses one, so it fits the text around it.
var recipe = ui.NewRecipe("text",
	ui.RecipeBase(
		ui.RootStyle(styles.M(0), styles.Data(styles.SelectorParam("truncate"), styles.Truncate())),
	),

	ui.RecipeVariant(ui.KeySize, string(SizeXs), ui.RootStyle(styles.TextXs())),
	ui.RecipeVariant(ui.KeySize, string(SizeSm), ui.RootStyle(styles.TextSm())),
	ui.RecipeVariant(ui.KeySize, string(SizeMd), ui.RootStyle(styles.TextBase())),
	ui.RecipeVariant(ui.KeySize, string(SizeLg), ui.RootStyle(styles.TextLg())),
	ui.RecipeVariant(ui.KeySize, string(SizeXl), ui.RootStyle(styles.TextXl())),
	ui.RecipeVariant(ui.KeySize, string(Size2xl), ui.RootStyle(styles.Text2xl())),

	ui.RecipeVariant(keyWeight, string(WeightLight), ui.RootStyle(styles.FontLight())),
	ui.RecipeVariant(keyWeight, string(WeightNormal), ui.RootStyle(styles.FontNormal())),
	ui.RecipeVariant(keyWeight, string(WeightMedium), ui.RootStyle(styles.FontMedium())),
	ui.RecipeVariant(keyWeight, string(WeightSemibold), ui.RootStyle(styles.FontSemibold())),
	ui.RecipeVariant(keyWeight, string(WeightBold), ui.RootStyle(styles.FontBold())),

	ui.RecipeVariant(keyTone, string(ToneMuted), ui.RootStyle(styles.TextColor(ui.TokenInkSoft))),
	ui.RecipeVariant(keyTone, string(ToneSubtle), ui.RootStyle(styles.TextColor(ui.TokenInkFaint))),
	ui.RecipeVariant(keyTone, string(ToneError), ui.RootStyle(styles.TextColor(ui.TokenInkError))),
	ui.RecipeVariant(keyTone, string(ToneWarning), ui.RootStyle(styles.TextColor(ui.TokenInkWarning))),
	ui.RecipeVariant(keyTone, string(ToneSuccess), ui.RootStyle(styles.TextColor(ui.TokenInkSuccess))),
	ui.RecipeVariant(keyTone, string(ToneInfo), ui.RootStyle(styles.TextColor(ui.TokenInkInfo))),
)
