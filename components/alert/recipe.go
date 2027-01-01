package alert

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the alert's default look. Apps can extend it.
var recipe = ui.NewRecipe("alert",
	ui.RecipeBase(
		ui.RootStyle(
			styles.Flex(), styles.ItemsStart(), styles.RoundedLg(), styles.TextColor(ui.TokenPaletteInk),
			styles.Border(), styles.BorderSolid(), styles.BorderTransparent(),
			// The close button hides the alert with the hidden attribute.
			styles.Is(styles.SelectorParam("[hidden]"), styles.Hidden()),
		),
		ui.PartStyle(partIndicator, styles.InlineFlex(), styles.FlexNone(), styles.ItemsCenter(), styles.JustifyCenter(), styles.DirectChildren(styles.WFull(), styles.HFull())),
		ui.PartStyle(partContent, styles.Flex(), styles.FlexCol(), styles.Gap(1), styles.FlexBy(value.Number(1)), styles.MinW(0)),
		ui.PartStyle(partTitle, styles.FontSemibold()),
		ui.PartStyle(partCloseArea, styles.FlexNone(), styles.NegMy(1), styles.NegMe(1)),
	),

	ui.RecipeVariant(ui.KeyVariant, string(Subtle),
		ui.RootStyle(styles.BgColor(ui.TokenPaletteSurfaceSoft)),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Surface),
		ui.RootStyle(styles.BgColor(ui.TokenPaletteSurfaceSoft), styles.BorderColor(ui.TokenPaletteSurfaceTint)),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Outline),
		ui.RootStyle(styles.BorderColor(ui.TokenPaletteEdge)),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Solid),
		ui.RootStyle(styles.BgColor(ui.TokenPaletteFill), styles.TextColor(ui.TokenPaletteOnFill)),
	),

	ui.RecipeVariant(ui.KeySize, string(SizeSm),
		ui.RootStyle(styles.Gap(2), styles.Px(3), styles.Py(2), styles.TextXs()),
		ui.PartStyle(partIndicator, styles.W(4), styles.H(4)),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeMd),
		ui.RootStyle(styles.Gap(3), styles.Px(4), styles.Py(3), styles.TextSm()),
		ui.PartStyle(partIndicator, styles.W(5), styles.H(5)),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeLg),
		ui.RootStyle(styles.Gap(3), styles.Px(4), styles.Py(4), styles.TextBase()),
		ui.PartStyle(partIndicator, styles.W(5), styles.H(5)),
	),

	ui.RecipeDefault(ui.KeyVariant, string(Subtle)),
	ui.RecipeDefault(ui.KeySize, string(SizeMd)),
)
