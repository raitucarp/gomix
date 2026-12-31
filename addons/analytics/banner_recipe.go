package analytics

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
)

// The banner's parts and variant key, as its recipe names them.
const (
	partRoot     = ui.RootPart
	partTitle    = "title"
	partMessage  = "message"
	partActions  = "actions"
	keyPlacement = ui.VariantKey("placement")
)

// bannerRecipe is the consent banner's look. Apps can extend it.
var bannerRecipe = ui.NewRecipe("analytics-consent-banner",
	ui.RecipeBase(
		ui.RootStyle(
			styles.Flex(), styles.FlexCol(), styles.Gap(3), styles.P(4),
			styles.BgColor(ui.TokenSurfaceCard), styles.TextColor(ui.TokenInk),
			styles.Border(), styles.BorderColor(ui.TokenEdge), styles.RoundedLg(), styles.ShadowLg(),
			styles.MaxW2xl(), styles.TextSm(),
		),
		ui.PartStyle(partTitle, styles.TextBase(), styles.FontSemibold()),
		ui.PartStyle(partMessage, styles.TextColor(ui.TokenInkSoft)),
		ui.PartStyle(partActions, styles.Flex(), styles.FlexWrap(), styles.Gap(2)),
	),
	ui.RecipeVariant(keyPlacement, string(PlacementFixed),
		ui.RootStyle(styles.Fixed(), styles.Bottom(4), styles.InsetX(4), styles.MxAuto(), styles.Z(50)),
	),
	ui.RecipeDefault(keyPlacement, string(PlacementFixed)),
)
