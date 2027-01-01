package popover

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the popover's default look. Apps can extend it.
//
// The positioner is the popover element: transparent, with padding that
// keeps the panel clear of the trigger. The content part inside it is the
// panel.
var recipe = ui.NewRecipe("popover",
	ui.RecipeBase(
		ui.RootStyle(styles.Contents()),
		ui.PartStyle(partTrigger,
			styles.InlineFlex(), styles.ItemsCenter(), styles.JustifyCenter(), styles.Gap(2), styles.H(10), styles.Px(4),
			styles.Border(), styles.BorderColor(ui.TokenEdge), styles.RoundedMd(), styles.BgColor(ui.TokenSurface), styles.TextColor(ui.TokenInk),
			styles.TextSm(), styles.FontMedium(), styles.CursorPointer(), styles.SelectNone(), styles.WhitespaceNowrap(),
			styles.Hover(styles.BgColor(ui.TokenSurfaceSoft)),
			styles.FocusVisible(styles.OutlineColor(ui.TokenPaletteHalo)),
		),
		ui.PartStyle(partPositioner,
			styles.Border(value.Number(0)), styles.P(2), styles.BgTransparent(), styles.TextColor(ui.TokenInk), styles.OverflowVisible(), styles.InsetAuto(),
			styles.TransitionOpacity(), styles.Duration(150),
			styles.Starting(styles.Open(styles.Opacity(value.Number(0)))),
		),
		ui.PartStyle(partContent,
			styles.Relative(), styles.Flex(), styles.FlexCol(),
			styles.BgColor(ui.TokenSurfaceCard), styles.Border(), styles.BorderColor(ui.TokenEdge), styles.RoundedLg(), styles.ShadowLg(),
			styles.TextSm(), styles.TextColor(ui.TokenInk),
		),
		ui.PartStyle(partArrow, arrowStyle()...),
		ui.PartStyle(partHeader, styles.Flex(), styles.FlexCol(), styles.Gap(1), styles.Px(4), styles.Pt(4), styles.Pe(10)),
		ui.PartStyle(partTitle, styles.M(0), styles.TextBase(), styles.FontSemibold(), styles.TextColor(ui.TokenInk)),
		ui.PartStyle(partDescription, styles.M(0), styles.TextSm(), styles.TextColor(ui.TokenInkSoft)),
		ui.PartStyle(partBody, styles.Flex(), styles.FlexCol(), styles.Gap(3), styles.P(4)),
		ui.PartStyle(partFooter, styles.Flex(), styles.ItemsCenter(), styles.JustifyEnd(), styles.Gap(2), styles.Px(4), styles.Pb(4)),
		ui.PartStyle(partCloseTrigger,
			styles.Absolute(), styles.Top(2), styles.End(2), styles.InlineFlex(), styles.ItemsCenter(), styles.JustifyCenter(), styles.W(7), styles.H(7),
			styles.Border(value.Number(0)), styles.RoundedMd(), styles.BgTransparent(), styles.TextColor(ui.TokenInkSoft), styles.CursorPointer(),
			styles.Hover(styles.BgColor(ui.TokenSurfaceSoft), styles.TextColor(ui.TokenInk)),
			styles.FocusVisible(styles.OutlineColor(ui.TokenPaletteHalo)),
		),
	),

	ui.RecipeVariant(ui.KeySize, string(SizeXs), ui.PartStyle(partContent, styles.W(48))),
	ui.RecipeVariant(ui.KeySize, string(SizeSm), ui.PartStyle(partContent, styles.W(64))),
	ui.RecipeVariant(ui.KeySize, string(SizeMd), ui.PartStyle(partContent, styles.W(80))),
	ui.RecipeVariant(ui.KeySize, string(SizeLg), ui.PartStyle(partContent, styles.W(96))),

	ui.RecipeDefault(ui.KeySize, string(SizeMd)),
)
