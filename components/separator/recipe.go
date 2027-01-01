package separator

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the separator's default look. Apps can extend it.
var recipe = ui.NewRecipe("separator",
	ui.RecipeBase(
		ui.RootStyle(styles.M(0), styles.Border(value.Number(0)), styles.BorderColor(ui.TokenEdge), styles.FlexNone()),
		ui.PartStyle(partLine, styles.Grow(), styles.Border(value.Number(0)), styles.BorderColor(ui.TokenEdge)),
		ui.PartStyle(partLabel, styles.FlexNone(), styles.TextSm(), styles.TextColor(ui.TokenInkSoft)),
	),

	ui.RecipeVariant(ui.KeyVariant, string(Solid), ui.RootStyle(styles.BorderSolid()), ui.PartStyle(partLine, styles.BorderSolid())),
	ui.RecipeVariant(ui.KeyVariant, string(Dashed), ui.RootStyle(styles.BorderDashed()), ui.PartStyle(partLine, styles.BorderDashed())),
	ui.RecipeVariant(ui.KeyVariant, string(Dotted), ui.RootStyle(styles.BorderDotted()), ui.PartStyle(partLine, styles.BorderDotted())),

	ui.RecipeVariant(ui.KeySize, string(SizeXs), ui.RootStyle(thicknessOf(0.5))),
	ui.RecipeVariant(ui.KeySize, string(SizeSm), ui.RootStyle(thicknessOf(1))),
	ui.RecipeVariant(ui.KeySize, string(SizeMd), ui.RootStyle(thicknessOf(2))),
	ui.RecipeVariant(ui.KeySize, string(SizeLg), ui.RootStyle(thicknessOf(3))),

	ui.RecipeVariant(ui.KeyOrientation, string(ui.OrientationHorizontal),
		ui.RootStyle(styles.BorderT(thickness)),
		ui.PartStyle(partLine, styles.BorderT(thickness)),
	),
	ui.RecipeVariant(ui.KeyOrientation, string(ui.OrientationVertical),
		ui.RootStyle(styles.BorderS(thickness), styles.SelfStretch(), styles.HAuto()),
		ui.PartStyle(partLine, styles.BorderS(thickness)),
	),

	ui.RecipeVariant(keyLabelled, "true",
		ui.RootStyle(styles.Flex(), styles.ItemsCenter(), styles.Gap(3), styles.Border(value.Number(0))),
	),
	ui.RecipeCompound(map[ui.VariantKey]string{keyLabelled: "true", ui.KeyOrientation: string(ui.OrientationVertical)},
		ui.RootStyle(styles.FlexCol()),
	),

	ui.RecipeDefault(ui.KeyVariant, string(Solid)),
	ui.RecipeDefault(ui.KeySize, string(SizeSm)),
	ui.RecipeDefault(ui.KeyOrientation, string(ui.OrientationHorizontal)),
)

// thicknessOf sets the line thickness to pixels.
func thicknessOf(pixels float64) styles.ApplyProp {
	return styles.CSSProperty(thickness.Property(), value.Px(pixels).Value())
}
