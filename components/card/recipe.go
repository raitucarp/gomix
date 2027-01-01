package card

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the card's default look. Apps can extend it.
var recipe = ui.NewRecipe("card",
	ui.RecipeBase(
		ui.RootStyle(
			styles.Flex(), styles.FlexCol(), styles.Relative(), styles.MinW(0), styles.OverflowHidden(),
			styles.RoundedXl(), styles.TextColor(ui.TokenInk), styles.TextStart(), styles.WrapBreakWord(),
		),
		ui.PartStyle(partMedia, styles.FlexNone(), styles.OverflowHidden(),
			styles.DirectChildren(styles.Block(), styles.WFull(), styles.HFull(), styles.ObjectCover()),
		),
		ui.PartStyle(partContent, styles.Flex(), styles.FlexCol(), styles.Grow(), styles.MinW(0)),
		ui.PartStyle(partHeader, styles.Flex(), styles.FlexCol(), styles.GapBy(value.Rem(0.375))),
		ui.PartStyle(partBody, styles.Flex(), styles.FlexCol(), styles.Grow()),
		ui.PartStyle(partFooter, styles.Flex(), styles.ItemsCenter(), styles.Gap(2)),
		ui.PartStyle(partTitle, styles.M(0), styles.FontSemibold()),
		ui.PartStyle(partDescription, styles.M(0), styles.TextColor(ui.TokenInkSoft), styles.TextSm()),
	),

	ui.RecipeVariant(ui.KeyVariant, string(Elevated),
		ui.RootStyle(styles.BgColor(ui.TokenSurfaceCard), styles.ShadowMd()),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Outline),
		ui.RootStyle(styles.BgColor(ui.TokenSurfaceCard), styles.Border(), styles.BorderColor(ui.TokenEdge)),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Subtle),
		ui.RootStyle(styles.BgColor(ui.TokenSurfaceTint)),
	),

	ui.RecipeVariant(ui.KeySize, string(SizeSm),
		ui.PartStyle(partHeader, styles.Px(4), styles.Pt(4)),
		ui.PartStyle(partBody, styles.P(4)),
		ui.PartStyle(partFooter, styles.Px(4), styles.Pb(4), styles.Is(styles.SelectorParam(afterHeader), styles.Pt(4))),
		ui.PartStyle(partTitle, styles.TextBase()),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeMd),
		ui.PartStyle(partHeader, styles.Px(6), styles.Pt(6)),
		ui.PartStyle(partBody, styles.P(6)),
		ui.PartStyle(partFooter, styles.Px(6), styles.Pb(6), styles.Is(styles.SelectorParam(afterHeader), styles.Pt(6))),
		ui.PartStyle(partTitle, styles.TextLg()),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeLg),
		ui.PartStyle(partHeader, styles.Px(7), styles.Pt(7)),
		ui.PartStyle(partBody, styles.P(7)),
		ui.PartStyle(partFooter, styles.Px(7), styles.Pb(7), styles.Is(styles.SelectorParam(afterHeader), styles.Pt(7))),
		ui.PartStyle(partTitle, styles.TextXl()),
	),

	ui.RecipeVariant(ui.KeyOrientation, string(ui.OrientationVertical)),
	ui.RecipeVariant(ui.KeyOrientation, string(ui.OrientationHorizontal),
		ui.RootStyle(styles.FlexRow()),
		ui.PartStyle(partMedia, styles.WFraction(0.4), styles.MaxW(64)),
	),

	ui.RecipeDefault(ui.KeyVariant, string(Outline)),
	ui.RecipeDefault(ui.KeySize, string(SizeMd)),
	ui.RecipeDefault(ui.KeyOrientation, string(ui.OrientationVertical)),
)

// afterHeader matches a part that comes straight after the card's header.
// The body's padding usually parts the header from the footer; a card
// with no body gives its footer that room instead, so the text never
// touches the actions.
const afterHeader = "[data-scope=card][data-part=header] + *"
