package api_reference

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the reference's default look. Apps can extend it.
var recipe = ui.NewRecipe("api-reference",
	ui.RecipeBase(
		ui.RootStyle(styles.Flex(), styles.FlexCol(), styles.Gap(10), styles.TextColor(ui.TokenInk), styles.MinW(0)),
		ui.PartStyle(partHeader, styles.Flex(), styles.FlexCol(), styles.Gap(3)),
		ui.PartStyle(partTitle, styles.M(0), styles.Text3xl(), styles.FontBold(), styles.Flex(), styles.FlexWrap(), styles.ItemsCenter(), styles.Gap(3)),
		ui.PartStyle(partDescription, styles.M(0), styles.TextColor(ui.TokenInkSoft), styles.LeadingBy(value.Number(1.6))),
		ui.PartStyle(partContents, styles.M(0), styles.P(0), styles.ListNone(), styles.Flex(), styles.FlexCol(), styles.Gap(1), styles.TextSm()),
		ui.PartStyle(partGroup, styles.Flex(), styles.FlexCol(), styles.Gap(5)),
		ui.PartStyle(partGroupTitle, styles.M(0), styles.Text2xl(), styles.FontSemibold()),
		ui.PartStyle(partOperation, styles.Flex(), styles.FlexCol(), styles.Gap(4), styles.P(6), styles.RoundedXl(), styles.Border(), styles.BorderColor(ui.TokenEdge), styles.BgColor(ui.TokenSurfaceCard), styles.ScrollMt(20)),
		ui.PartStyle(partSignature, styles.Flex(), styles.FlexWrap(), styles.ItemsCenter(), styles.Gap(3)),
		ui.PartStyle(partPath, styles.FontMono(), styles.TextSm(), styles.BreakAll()),
		ui.PartStyle(partSummary, styles.M(0), styles.TextLg(), styles.FontSemibold()),
		ui.PartStyle(partSubheading, styles.M(0), styles.TextXs(), styles.FontSemibold(), styles.Uppercase(), styles.TrackingWide(), styles.TextColor(ui.TokenInkSoft)),
		ui.PartStyle(partFields, styles.M(0), styles.Flex(), styles.FlexCol(), styles.Gap(2), styles.TextSm()),
		ui.PartStyle(partField, styles.Flex(), styles.FlexWrap(), styles.ItemsCenter(), styles.Gap(3)),
		ui.PartStyle(partFieldName, styles.FontMono(), styles.MinW(32), styles.BreakAll()),
		ui.PartStyle(partFieldValue, styles.M(0), styles.Flex(), styles.FlexWrap(), styles.ItemsCenter(), styles.Gap(2)),
		ui.PartStyle(partNote, styles.TextColor(ui.TokenInkSoft)),
		ui.PartStyle(partType, styles.FontMono(), styles.TextColor(ui.TokenInkInfo)),
	),
)
