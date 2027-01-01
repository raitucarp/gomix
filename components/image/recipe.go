package image

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the image's default look. Apps can extend it.
var recipe = ui.NewRecipe("image",
	ui.RecipeBase(
		ui.RootStyle(styles.InlineBlock(), styles.Relative(), styles.MaxWFull(), styles.AlignMiddle(), styles.OverflowHidden()),
		ui.PartStyle(partPicture, styles.Block(), styles.WFull(), styles.HFull()),
		ui.PartStyle(partFallback,
			styles.Hidden(), styles.Absolute(), styles.Inset(0), styles.ItemsCenter(), styles.JustifyCenter(),
			styles.BgColor(ui.TokenSurfaceTint), styles.TextColor(ui.TokenInkFaint),
			styles.In(styles.SelectorParam(`[data-state="error"]`), styles.Flex()),
		),
		ui.PartStyle(partPicture,
			styles.In(styles.SelectorParam(`[data-state="error"]:has(> .gomix-image__fallback)`), styles.Invisible()),
		),
	),

	ui.RecipeVariant(keyFit, string(FitCover), ui.PartStyle(partPicture, styles.ObjectCover())),
	ui.RecipeVariant(keyFit, string(FitContain), ui.PartStyle(partPicture, styles.ObjectContain())),
	ui.RecipeVariant(keyFit, string(FitFill), ui.PartStyle(partPicture, styles.ObjectFill())),
	ui.RecipeVariant(keyFit, string(FitNone), ui.PartStyle(partPicture, styles.ObjectNone())),
	ui.RecipeVariant(keyFit, string(FitScaleDown), ui.PartStyle(partPicture, styles.ObjectScaleDown())),

	ui.RecipeVariant(keyAspectRatio, string(AspectRatioSquare), ui.RootStyle(styles.Aspect(value.Ratio(value.Number(1), value.Number(1))))),
	ui.RecipeVariant(keyAspectRatio, string(AspectRatioPortrait), ui.RootStyle(styles.Aspect(value.Ratio(value.Number(3), value.Number(4))))),
	ui.RecipeVariant(keyAspectRatio, string(AspectRatioLandscape), ui.RootStyle(styles.Aspect(value.Ratio(value.Number(4), value.Number(3))))),
	ui.RecipeVariant(keyAspectRatio, string(AspectRatioVideo), ui.RootStyle(styles.Aspect(value.Ratio(value.Number(16), value.Number(9))))),
	ui.RecipeVariant(keyAspectRatio, string(AspectRatioWide), ui.RootStyle(styles.Aspect(value.Ratio(value.Number(21), value.Number(9))))),

	ui.RecipeVariant(keyShape, string(ShapeSquare), ui.RootStyle(styles.RoundedNone())),
	ui.RecipeVariant(keyShape, string(ShapeRounded), ui.RootStyle(styles.RoundedLg())),
	ui.RecipeVariant(keyShape, string(ShapeCircle), ui.RootStyle(styles.Rounded(value.Px(9999)))),

	ui.RecipeDefault(keyFit, string(FitCover)),
	ui.RecipeDefault(keyShape, string(ShapeSquare)),
)
