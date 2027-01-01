package call_to_action

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the call to action's default look. Apps can extend it.
var recipe = ui.NewRecipe("call-to-action",
	ui.RecipeBase(
		ui.RootStyle(styles.BoxBorder(), styles.WFull(), styles.Flex(), styles.FlexCol(), styles.Gap(6), styles.Px(6), styles.Py(10), styles.Md(styles.Px(12)), styles.RoundedXl(), styles.Border(), styles.BorderTransparent()),
		ui.PartStyle(partContent, styles.Flex(), styles.FlexCol(), styles.Gap(2)),
		ui.PartStyle(partTitle, styles.M(0), styles.Text2xl(), styles.Md(styles.Text3xl()), styles.FontBold(), styles.TextBalance()),
		ui.PartStyle(partDescription, styles.M(0), styles.TextLg(), styles.Opacity(value.Number(0.85)), styles.TextPretty()),
		ui.PartStyle(partActions, styles.Flex(), styles.FlexWrap(), styles.Gap(3)),
	),

	ui.RecipeVariant(ui.KeyVariant, string(Solid),
		ui.RootStyle(styles.BgColor(ui.TokenPaletteFill), styles.TextColor(ui.TokenPaletteOnFill)),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Subtle),
		ui.RootStyle(styles.BgColor(ui.TokenPaletteSurfaceSoft), styles.TextColor(ui.TokenInk)),
		ui.PartStyle(partTitle, styles.TextColor(ui.TokenPaletteInk)),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Outline),
		ui.RootStyle(styles.BorderColor(ui.TokenPaletteEdge), styles.TextColor(ui.TokenInk)),
	),

	ui.RecipeVariant(KeyLayout, string(LayoutCentered),
		ui.RootStyle(styles.ItemsCenter(), styles.TextCenter()),
		ui.PartStyle(partContent, styles.ItemsCenter(), styles.MaxW2xl()),
		ui.PartStyle(partActions, styles.JustifyCenter()),
	),
	ui.RecipeVariant(KeyLayout, string(LayoutSplit),
		ui.RootStyle(styles.Md(styles.FlexRow(), styles.ItemsCenter(), styles.JustifyBetween())),
		ui.PartStyle(partActions, styles.Md(styles.ShrinkBy(value.Number(0)))),
	),

	ui.RecipeDefault(ui.KeyVariant, string(Subtle)),
	ui.RecipeDefault(KeyLayout, string(LayoutCentered)),
)
