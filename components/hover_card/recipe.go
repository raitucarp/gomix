package hover_card

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the hover card's default look. Apps can extend it.
var recipe = ui.NewRecipe("hover-card",
	ui.RecipeBase(
		ui.RootStyle(styles.Contents()),
		ui.PartStyle(partTrigger,
			styles.TextColor(ui.TokenPaletteInk), styles.FontMedium(), styles.Underline(), styles.UnderlineOffset(4),
			styles.Hover(styles.TextColor(ui.TokenPaletteSurfaceStrong)),
			styles.FocusVisible(styles.OutlineColor(ui.TokenPaletteHalo)),
		),
		ui.PartStyle(partPositioner,
			styles.Border(value.Number(0)), styles.P(2), styles.BgTransparent(), styles.TextColor(ui.TokenInk), styles.OverflowVisible(), styles.InsetAuto(),
			styles.TransitionOpacity(), styles.Duration(150),
			styles.Starting(styles.Open(styles.Opacity(value.Number(0)))),
		),
		ui.PartStyle(partContent,
			styles.Relative(), styles.Flex(), styles.FlexCol(), styles.Gap(3), styles.P(4),
			styles.BgColor(ui.TokenSurfaceCard), styles.Border(), styles.BorderColor(ui.TokenEdge), styles.RoundedLg(), styles.ShadowLg(),
			styles.TextSm(), styles.TextColor(ui.TokenInk),
		),
	),

	ui.RecipeVariant(ui.KeySize, string(SizeXs), ui.PartStyle(partContent, styles.W(48))),
	ui.RecipeVariant(ui.KeySize, string(SizeSm), ui.PartStyle(partContent, styles.W(64))),
	ui.RecipeVariant(ui.KeySize, string(SizeMd), ui.PartStyle(partContent, styles.W(80))),
	ui.RecipeVariant(ui.KeySize, string(SizeLg), ui.PartStyle(partContent, styles.W(96))),

	ui.RecipeDefault(ui.KeySize, string(SizeMd)),
)
