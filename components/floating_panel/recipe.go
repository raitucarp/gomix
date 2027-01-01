package floating_panel

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the floating panel's default look. Apps can extend it.
//
// The positioner is the popover element, placed and sized by the
// behaviour; the content part inside it is the panel.
var recipe = ui.NewRecipe("floating-panel",
	ui.RecipeBase(
		ui.RootStyle(styles.Contents()),
		ui.PartStyle(partTrigger,
			styles.InlineFlex(), styles.ItemsCenter(), styles.JustifyCenter(), styles.Gap(2), styles.H(10), styles.Px(4),
			styles.Border(), styles.BorderColor(ui.TokenEdge), styles.RoundedMd(), styles.BgColor(ui.TokenSurface), styles.TextColor(ui.TokenInk),
			styles.TextSm(), styles.FontMedium(), styles.CursorPointer(), styles.WhitespaceNowrap(),
			styles.Hover(styles.BgColor(ui.TokenSurfaceSoft)),
			styles.FocusVisible(styles.OutlineColor(ui.TokenPaletteHalo)),
		),
		ui.PartStyle(partPositioner,
			styles.Border(value.Number(0)), styles.P(0), styles.M(0), styles.InsetAuto(), styles.BgTransparent(), styles.TextColor(ui.TokenInk),
			styles.OverflowVisible(), styles.MaxWNone(), styles.MaxHNone(), styles.W(80), styles.H(64),
			styles.TransitionOpacity(), styles.Duration(150),
			styles.Open(styles.Opacity(value.Number(1))),
			styles.Starting(styles.Open(styles.Opacity(value.Number(0)))),
		),
		ui.PartStyle(partContent,
			styles.Relative(), styles.Flex(), styles.FlexCol(), styles.WFull(), styles.HFull(), styles.OverflowHidden(),
			styles.BgColor(ui.TokenSurfaceCard), styles.Border(), styles.BorderColor(ui.TokenEdge), styles.RoundedLg(), styles.ShadowLg(),
			styles.In(styles.SelectorParam("[data-stage=maximized]"), styles.RoundedNone()),
		),
		ui.PartStyle(partHeader,
			styles.Flex(), styles.ItemsCenter(), styles.Gap(2), styles.Ps(3), styles.Pe(1), styles.Py(1), styles.MinH(10), styles.FlexNone(),
			styles.BorderB(), styles.BorderColor(ui.TokenEdgeFaint), styles.BgColor(ui.TokenSurfaceSoft),
			styles.CursorMove(), styles.SelectNone(), styles.TouchNone(),
			styles.FocusVisible(styles.OutlineColor(ui.TokenPaletteHalo)),
			styles.In(styles.SelectorParam("[data-stage=maximized]"), styles.CursorDefault()),
			styles.In(styles.SelectorParam("[data-stage=minimized]"), styles.BorderB(value.Number(0))),
		),
		ui.PartStyle(partTitle, styles.FlexAuto(), styles.TextSm(), styles.FontSemibold(), styles.Truncate()),
		ui.PartStyle(partControl, styles.Flex(), styles.ItemsCenter(), styles.Gap(1), styles.FlexNone()),
		ui.PartStyle(partStageTrigger, controlButtonLook()...),
		ui.PartStyle(partStageTrigger, styles.Is(styles.SelectorParam("[hidden]"), styles.Hidden())),
		ui.PartStyle(partCloseTrigger, controlButtonLook()...),
		ui.PartStyle(partBody,
			styles.FlexAuto(), styles.MinH(0), styles.OverflowAuto(), styles.P(4), styles.TextSm(),
			styles.In(styles.SelectorParam("[data-stage=minimized]"), styles.Hidden()),
		),
		ui.PartStyle(partResizeTrigger,
			styles.Absolute(), styles.Z(10), styles.TouchNone(),
			styles.In(styles.SelectorParam(":is([data-stage], [data-disable-resize])"), styles.Hidden()),
		),
		ui.PartStyle(partResizeTrigger, resizeTriggerPlacements()...),
	),

	ui.RecipeVariant(ui.KeySize, string(SizeSm),
		ui.PartStyle(partBody, styles.P(3), styles.TextXs()),
		ui.PartStyle(partTitle, styles.TextXs()),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeMd)),

	ui.RecipeDefault(ui.KeySize, string(SizeMd)),
)

// controlButtonLook is how the buttons in the header look.
func controlButtonLook() []styles.ApplyProp {
	return []styles.ApplyProp{
		styles.InlineFlex(), styles.ItemsCenter(), styles.JustifyCenter(), styles.W(7), styles.H(7), styles.RoundedMd(),
		styles.Border(value.Number(0)), styles.BgTransparent(), styles.TextColor(ui.TokenInkSoft), styles.CursorPointer(),
		styles.Hover(styles.BgColor(ui.TokenSurfaceTint), styles.TextColor(ui.TokenInk)),
		styles.FocusVisible(styles.OutlineColor(ui.TokenPaletteHalo)),
	}
}

// resizeTriggerPlacements lays each resize trigger along its edge or on
// its corner.
func resizeTriggerPlacements() []styles.ApplyProp {
	return []styles.ApplyProp{
		styles.Data(styles.SelectorParam("axis=top"), styles.Top(-1), styles.InsetX(2), styles.H(2), styles.CursorNsResize()),
		styles.Data(styles.SelectorParam("axis=bottom"), styles.Bottom(-1), styles.InsetX(2), styles.H(2), styles.CursorNsResize()),
		styles.Data(styles.SelectorParam("axis=start"), styles.Start(-1), styles.InsetY(2), styles.W(2), styles.CursorEwResize()),
		styles.Data(styles.SelectorParam("axis=end"), styles.End(-1), styles.InsetY(2), styles.W(2), styles.CursorEwResize()),
		styles.Data(styles.SelectorParam("axis=top-start"), styles.Top(-1), styles.Start(-1), styles.W(3), styles.H(3), styles.CursorNwseResize()),
		styles.Data(styles.SelectorParam("axis=bottom-end"), styles.Bottom(-1), styles.End(-1), styles.W(3), styles.H(3), styles.CursorNwseResize()),
		styles.Data(styles.SelectorParam("axis=top-end"), styles.Top(-1), styles.End(-1), styles.W(3), styles.H(3), styles.CursorNeswResize()),
		styles.Data(styles.SelectorParam("axis=bottom-start"), styles.Bottom(-1), styles.Start(-1), styles.W(3), styles.H(3), styles.CursorNeswResize()),
	}
}
