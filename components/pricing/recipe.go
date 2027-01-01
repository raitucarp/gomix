package pricing

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the pricing section's default look. Apps can extend it.
var recipe = ui.NewRecipe("pricing",
	ui.RecipeBase(
		ui.RootStyle(styles.BoxBorder(), styles.WFull(), styles.Flex(), styles.FlexCol(), styles.ItemsCenter(), styles.Gap(8)),
		ui.PartStyle(partSwitch,
			styles.InlineFlex(), styles.Gap(1), styles.P(1), styles.M(0), styles.Border(), styles.BorderColor(ui.TokenEdge), styles.RoundedFull(),
			styles.BgColor(ui.TokenSurfaceSoft),
		),
		ui.PartStyle(partSwitchLabel, styles.SrOnly()),
		ui.PartStyle(partOption,
			styles.Px(4), styles.Py(1.5), styles.RoundedFull(), styles.TextSm(), styles.FontMedium(), styles.TextColor(ui.TokenInkSoft),
			styles.CursorPointer(), styles.TransitionColors(),
		),
		ui.PartStyle(partOptionInput, styles.SrOnly()),
		ui.PartStyle(partPlans, styles.Grid(), styles.WFull(), styles.Gap(6), styles.ItemsStretch(), styles.Md(styles.GridCols(3))),
		ui.PartStyle(partPlan,
			styles.Flex(), styles.FlexCol(), styles.Gap(4), styles.P(6), styles.RoundedXl(),
			styles.Border(), styles.BorderColor(ui.TokenEdge), styles.BgColor(ui.TokenSurfaceCard), styles.TextColor(ui.TokenInk),
		),
		ui.PartStyle(partPlanHeader, styles.Flex(), styles.FlexWrap(), styles.ItemsCenter(), styles.JustifyBetween(), styles.Gap(2)),
		ui.PartStyle(partPlanName, styles.M(0), styles.TextLg(), styles.FontSemibold()),
		ui.PartStyle(partBadge,
			styles.Px(2), styles.Py(0.5), styles.RoundedFull(), styles.TextXs(), styles.FontMedium(),
			styles.BgColor(ui.TokenPaletteSurfaceSoft), styles.TextColor(ui.TokenPaletteInk),
		),
		ui.PartStyle(partDescription, styles.M(0), styles.TextSm(), styles.TextColor(ui.TokenInkSoft)),
		ui.PartStyle(partPrice, styles.M(0), styles.Flex(), styles.ItemsBaseline(), styles.FlexWrap(), styles.Gap(1.5)),
		ui.PartStyle(partAmount, styles.Text4xl(), styles.FontBold(), styles.TabularNums()),
		ui.PartStyle(partUnit, styles.TextSm(), styles.TextColor(ui.TokenInkSoft)),
		ui.PartStyle(partFeatures, styles.Flex(), styles.FlexCol(), styles.Gap(2), styles.M(0), styles.P(0), styles.ListNone(), styles.TextSm(), styles.Grow()),
		ui.PartStyle(partFeature, styles.Flex(), styles.ItemsStart(), styles.Gap(2)),
		ui.PartStyle(partCheck, styles.W(4), styles.H(4), styles.Mt(0.5), styles.ShrinkBy(value.Number(0)), styles.TextColor(ui.TokenPaletteInk)),
		ui.PartStyle(partAction, styles.Flex(), styles.FlexCol(), styles.DirectChildren(styles.WFull())),
	),
	ui.RecipeStylesheet(stylesheet),
)
