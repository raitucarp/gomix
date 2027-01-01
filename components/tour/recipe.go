package tour

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the tour's default look. Apps can extend it.
//
// The spotlight is a transparent box over the target with a vast, half
// transparent black outline, so everything but the target is dimmed, in
// either colour scheme, while the page stays usable.
var recipe = ui.NewRecipe("tour",
	ui.RecipeBase(
		ui.RootStyle(styles.Contents()),
		ui.PartStyle(partSpotlight,
			styles.Fixed(), styles.M(0), styles.P(0), styles.Border(value.Number(0)), styles.BgTransparent(), styles.RoundedMd(), styles.OverflowVisible(),
			styles.Outline(value.Rem(400)), styles.OutlineSolid(), styles.OutlineBlackAlpha(600),
			styles.PointerEventsNone(),
			styles.Transition(value.Literal("top, left, width, height")), styles.Duration(250), styles.Ease(value.Literal("ease-out")),
			styles.MotionReduce(styles.TransitionNone()),
		),
		ui.PartStyle(partContent,
			styles.Flex(), styles.FlexCol(), styles.Gap(2), styles.MaxWBy(value.Calc(value.Subtract(value.Percent(100), value.Rem(2)))), styles.P(4),
			styles.RoundedLg(), styles.Border(), styles.BorderColor(ui.TokenEdge), styles.BgColor(ui.TokenSurfaceCard), styles.TextColor(ui.TokenInk), styles.ShadowLg(),
			styles.Not(styles.SelectorParam(":popover-open"), styles.Hidden()),
			styles.FocusVisible(styles.OutlineColor(ui.TokenPaletteHalo)),
		),
		ui.PartStyle(partCloseTrigger,
			styles.Absolute(), styles.Top(2), styles.End(2), styles.InlineFlex(), styles.ItemsCenter(), styles.JustifyCenter(), styles.W(7), styles.H(7), styles.RoundedMd(),
			styles.Border(value.Number(0)), styles.BgTransparent(), styles.TextColor(ui.TokenInkSoft), styles.CursorPointer(),
			styles.Hover(styles.BgColor(ui.TokenSurfaceTint), styles.TextColor(ui.TokenInk)),
			styles.FocusVisible(styles.OutlineColor(ui.TokenPaletteHalo)),
		),
		ui.PartStyle(partTitle, styles.M(0), styles.Pe(8), styles.FontSemibold(), styles.TextBase()),
		ui.PartStyle(partDescription, styles.TextSm(), styles.TextColor(ui.TokenInkSoft)),
		ui.PartStyle(partControl, styles.Flex(), styles.ItemsCenter(), styles.JustifyBetween(), styles.Gap(3), styles.Mt(2)),
		ui.PartStyle(partProgressText, styles.TextXs(), styles.TextColor(ui.TokenInkSoft)),
		ui.PartStyle(partActions, styles.Flex(), styles.Gap(2)),
		ui.PartStyle(partActionTrigger,
			buttonStyle(
				styles.Data(append([]styles.ApplyProp{styles.SelectorParam("importance=primary")}, primaryStyle...)...),
				styles.Data(styles.SelectorParam("importance=secondary"), styles.BgTransparent(), styles.BorderColor(ui.TokenEdge), styles.Hover(styles.BgColor(ui.TokenSurfaceTint))),
			)...,
		),
		ui.PartStyle(partTrigger, buttonStyle(primaryStyle...)...),
	),

	ui.RecipeVariant(ui.KeySize, string(SizeSm), ui.PartStyle(partContent, styles.W(64))),
	ui.RecipeVariant(ui.KeySize, string(SizeMd), ui.PartStyle(partContent, styles.W(80))),
	ui.RecipeVariant(ui.KeySize, string(SizeLg), ui.PartStyle(partContent, styles.W(96))),

	ui.RecipeDefault(ui.KeySize, string(SizeMd)),
)

// primaryStyle fills a button with the palette's colour.
var primaryStyle = []styles.ApplyProp{
	styles.BgColor(ui.TokenPaletteFill), styles.TextColor(ui.TokenPaletteOnFill), styles.BorderTransparent(),
	styles.Hover(styles.BgColor(ui.TokenPaletteFillHover)),
}

// buttonStyle is the shape of the tour's buttons, with extra props.
func buttonStyle(extra ...styles.ApplyProp) []styles.ApplyProp {
	return append([]styles.ApplyProp{
		styles.InlineFlex(), styles.ItemsCenter(), styles.JustifyCenter(), styles.Gap(2), styles.H(8), styles.Px(3), styles.RoundedMd(),
		styles.TextSm(), styles.FontMedium(), styles.TextColor(ui.TokenInk), styles.Border(), styles.CursorPointer(),
		styles.TransitionColors(), styles.Duration(150),
		styles.FocusVisible(styles.OutlineColor(ui.TokenPaletteHalo)),
	}, extra...)
}
