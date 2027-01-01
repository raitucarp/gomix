package skeleton

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the skeleton's default look. Apps can extend it.
var recipe = ui.NewRecipe("skeleton",
	ui.RecipeBase(
		ui.RootStyle(styles.Data(styles.SelectorParam("loading"),
			styles.RoundedSm(), styles.TextTransparent(), styles.PointerEventsNone(), styles.SelectNone(), styles.BgColor(ui.TokenSurfaceStrong),
			styles.DirectChildren(styles.Invisible()),
		)),
		ui.PartStyle(partCircle, styles.FlexNone(), styles.Rounded(value.Literal("9999px")), styles.BgColor(ui.TokenSurfaceStrong)),
		ui.PartStyle(partText, styles.Flex(), styles.FlexCol(), styles.Gap(2), styles.WFull()),
		ui.PartStyle(partLine, styles.H(4), styles.WFull(), styles.RoundedSm(), styles.BgColor(ui.TokenSurfaceStrong), styles.Last(styles.WBy(value.Percent(80)))),
	),

	ui.RecipeVariant(ui.KeyVariant, string(Pulse), placeholders(styles.AnimatePulse())...),
	ui.RecipeVariant(ui.KeyVariant, string(Shine)),
	ui.RecipeVariant(ui.KeyVariant, string(Still), placeholders(styles.AnimateNone())...),

	ui.RecipeVariant(ui.KeySize, string(SizeXs), ui.PartStyle(partCircle, styles.W(6), styles.H(6))),
	ui.RecipeVariant(ui.KeySize, string(SizeSm), ui.PartStyle(partCircle, styles.W(8), styles.H(8))),
	ui.RecipeVariant(ui.KeySize, string(SizeMd), ui.PartStyle(partCircle, styles.W(10), styles.H(10))),
	ui.RecipeVariant(ui.KeySize, string(SizeLg), ui.PartStyle(partCircle, styles.W(12), styles.H(12))),
	ui.RecipeVariant(ui.KeySize, string(SizeXl), ui.PartStyle(partCircle, styles.W(16), styles.H(16))),

	ui.RecipeDefault(ui.KeyVariant, string(Pulse)),

	ui.RecipeStylesheet(stylesheet),
)

// placeholders styles every loading placeholder: a box still loading, a
// circle and each line of text.
func placeholders(props ...styles.ApplyProp) []ui.PartProps {
	return []ui.PartProps{
		ui.RootStyle(styles.Data(append([]styles.ApplyProp{styles.SelectorParam("loading")}, props...)...)),
		ui.PartStyle(partCircle, props...),
		ui.PartStyle(partLine, props...),
	}
}
