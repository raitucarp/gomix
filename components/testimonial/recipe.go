package testimonial

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the testimonial's default look. Apps can extend it.
var recipe = ui.NewRecipe("testimonial",
	ui.RecipeBase(
		ui.RootStyle(styles.BoxBorder(), styles.M(0), styles.Flex(), styles.FlexCol(), styles.Gap(5), styles.P(6), styles.RoundedXl(), styles.TextColor(ui.TokenInk)),
		ui.PartStyle(partQuote, styles.M(0), styles.TextLg(), styles.LeadingBy(value.Number(1.6)), styles.TextPretty()),
		ui.PartStyle(partAuthor, styles.Flex(), styles.ItemsCenter(), styles.Gap(3), styles.MtAuto()),
		ui.PartStyle(partDetails, styles.Flex(), styles.FlexCol(), styles.MinW(0)),
		ui.PartStyle(partName, styles.NotItalic(), styles.FontSemibold(), styles.TextSm()),
		ui.PartStyle(partRole, styles.TextSm(), styles.TextColor(ui.TokenInkSoft)),
	),

	ui.RecipeVariant(ui.KeyVariant, string(Outline),
		ui.RootStyle(styles.Border(), styles.BorderColor(ui.TokenEdge), styles.BgColor(ui.TokenSurfaceCard)),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Subtle),
		ui.RootStyle(styles.BgColor(ui.TokenSurfaceSoft)),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Plain),
		ui.RootStyle(styles.P(0)),
	),

	ui.RecipeDefault(ui.KeyVariant, string(Outline)),
)
