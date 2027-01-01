package empty_state

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
)

// recipe is the empty state's default look. Apps can extend it.
var recipe = ui.NewRecipe("empty-state",
	ui.RecipeBase(
		ui.RootStyle(styles.BoxBorder(), styles.WFull()),
		ui.PartStyle(partContent, styles.Flex(), styles.FlexCol(), styles.ItemsCenter(), styles.JustifyCenter(), styles.TextCenter()),
		ui.PartStyle(partIndicator,
			styles.Flex(), styles.ItemsCenter(), styles.JustifyCenter(), styles.TextColor(ui.TokenInkFaint),
			styles.DirectChildren(styles.WFull(), styles.HFull()),
		),
		ui.PartStyle(partTitle, styles.M(0), styles.FontSemibold(), styles.TextColor(ui.TokenInk)),
		ui.PartStyle(partDescription, styles.M(0), styles.TextColor(ui.TokenInkSoft), styles.MaxW(96)),
		ui.PartStyle(partActions, styles.Flex(), styles.FlexWrap(), styles.JustifyCenter(), styles.Gap(2), styles.Mt(2)),
	),

	ui.RecipeVariant(ui.KeySize, string(SizeSm),
		ui.RootStyle(styles.Px(4), styles.Py(6)),
		ui.PartStyle(partContent, styles.Gap(3)),
		ui.PartStyle(partIndicator, styles.W(8), styles.H(8)),
		ui.PartStyle(partTitle, styles.TextBase()),
		ui.PartStyle(partDescription, styles.TextSm()),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeMd),
		ui.RootStyle(styles.Px(8), styles.Py(12)),
		ui.PartStyle(partContent, styles.Gap(4)),
		ui.PartStyle(partIndicator, styles.W(10), styles.H(10)),
		ui.PartStyle(partTitle, styles.TextLg()),
		ui.PartStyle(partDescription, styles.TextSm()),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeLg),
		ui.RootStyle(styles.Px(12), styles.Py(16)),
		ui.PartStyle(partContent, styles.Gap(6)),
		ui.PartStyle(partIndicator, styles.W(12), styles.H(12)),
		ui.PartStyle(partTitle, styles.TextXl()),
		ui.PartStyle(partDescription, styles.TextBase()),
	),

	ui.RecipeDefault(ui.KeySize, string(SizeMd)),
)
