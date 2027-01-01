package data_list

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the data list's default look. Apps can extend it.
var recipe = ui.NewRecipe("data-list",
	ui.RecipeBase(
		ui.RootStyle(styles.Flex(), styles.FlexCol(), styles.M(0)),
		ui.PartStyle(partItem, styles.Flex()),
		ui.PartStyle(partItemLabel, styles.Flex(), styles.ItemsCenter(), styles.Gap(1)),
		ui.PartStyle(partItemValue, styles.Flex(), styles.MinW(0), styles.Grow(), styles.M(0)),
	),

	ui.RecipeVariant(ui.KeyVariant, string(Subtle),
		ui.PartStyle(partItemLabel, styles.TextColor(ui.TokenInkSoft)),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Bold),
		ui.PartStyle(partItemLabel, styles.FontMedium()),
		ui.PartStyle(partItemValue, styles.TextColor(ui.TokenInkSoft)),
	),

	ui.RecipeVariant(ui.KeyOrientation, string(ui.OrientationVertical),
		ui.PartStyle(partItem, styles.FlexCol(), styles.Gap(1)),
	),
	ui.RecipeVariant(ui.KeyOrientation, string(ui.OrientationHorizontal),
		ui.PartStyle(partItem, styles.FlexRow(), styles.ItemsCenter(), styles.Gap(4)),
		ui.PartStyle(partItemLabel, styles.MinWBy(value.Rem(7.5)), styles.FlexNone()),
	),

	ui.RecipeVariant(ui.KeySize, string(SizeSm),
		ui.RootStyle(styles.Gap(3)),
		ui.PartStyle(partItem, styles.TextXs()),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeMd),
		ui.RootStyle(styles.Gap(4)),
		ui.PartStyle(partItem, styles.TextSm()),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeLg),
		ui.RootStyle(styles.Gap(5)),
		ui.PartStyle(partItem, styles.TextBase()),
	),

	ui.RecipeVariant(keyDivided, dividedOn,
		ui.PartStyle(partItem, styles.BorderT(), styles.BorderColor(ui.TokenEdgeSoft), styles.First(styles.BorderT(value.Number(0)))),
	),
	ui.RecipeCompound(map[ui.VariantKey]string{ui.KeySize: string(SizeSm), keyDivided: dividedOn},
		ui.PartStyle(partItem, styles.Pt(3), styles.First(styles.Pt(0))),
	),
	ui.RecipeCompound(map[ui.VariantKey]string{ui.KeySize: string(SizeMd), keyDivided: dividedOn},
		ui.PartStyle(partItem, styles.Pt(4), styles.First(styles.Pt(0))),
	),
	ui.RecipeCompound(map[ui.VariantKey]string{ui.KeySize: string(SizeLg), keyDivided: dividedOn},
		ui.PartStyle(partItem, styles.Pt(5), styles.First(styles.Pt(0))),
	),

	ui.RecipeDefault(ui.KeyVariant, string(Subtle)),
	ui.RecipeDefault(ui.KeyOrientation, string(ui.OrientationVertical)),
	ui.RecipeDefault(ui.KeySize, string(SizeMd)),
)
