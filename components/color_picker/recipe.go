package color_picker

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// hiddenWhileHidden keeps a part with the hidden attribute out of view,
// though the recipe gives it a display.
var hiddenWhileHidden = styles.Is(styles.SelectorParam("[hidden]"), styles.Hidden())

// closedPopover keeps the popover content out of view while closed, though
// the recipe gives it a display.
var closedPopover = styles.Is(styles.SelectorParam("[popover]:not(:popover-open)"), styles.Hidden())

// thumbLook is the look the area thumb and the slider thumbs share: a
// circle of the colour with a light edge.
var thumbLook = []styles.ApplyProp{
	styles.Absolute(), styles.W(4), styles.H(4), styles.MtBy(value.Px(-8.0)), styles.MsBy(value.Px(-8.0)), circle,
	styles.BgCurrent(), thumbEdge, thumbEdgeColor, styles.OutlineNone(), styles.CursorPointer(),
	styles.FocusVisible(focusRing, focusRingColor),
}

// swatchLook is a colour chip: the element's text colour, painted by a
// pseudo-element over a checkerboard, as on a colour swatch.
var swatchLook = []styles.ApplyProp{
	styles.Relative(), styles.InlineBlock(), styles.FlexNone(), styles.OverflowHidden(), styles.RoundedSm(), styles.W(5), styles.H(5),
	styles.Bg(checkerboard), styles.BgSize(checkerboardTile),
	styles.After(styles.Content(value.Literal(`""`)), styles.Absolute(), styles.Inset(0), styles.BgCurrent(), hairline, hairlineColor, styles.RoundedSm()),
}

// buttonLook is the look of the small square buttons.
var buttonLook = []styles.ApplyProp{
	styles.InlineFlex(), styles.ItemsCenter(), styles.JustifyCenter(), styles.FlexNone(),
	styles.Border(), styles.BorderColor(ui.TokenEdge), styles.RoundedMd(), styles.BgColor(ui.TokenSurface), styles.TextColor(ui.TokenInk),
	styles.CursorPointer(), styles.TransitionColors(),
	styles.Hover(styles.BgColor(ui.TokenSurfaceTint)),
	styles.FocusVisible(styles.OutlineNone(), focusRing, focusRingColor),
	styles.Disabled(styles.CursorNotAllowed(), styles.Opacity(value.Number(0.5))),
}

// fieldLook is the look of the format select and the channel inputs.
var fieldLook = []styles.ApplyProp{
	styles.H(8), styles.MinW(0), styles.Border(), styles.BorderColor(ui.TokenEdge), styles.RoundedSm(), styles.BgColor(ui.TokenSurface),
	styles.TextColor(ui.TokenInk), styles.TextXs(), styles.OutlineNone(),
	styles.Focus(styles.BorderColor(ui.TokenPaletteHalo), focusRing, focusRingColor),
}

// recipe is the colour picker's default look.
var recipe = ui.NewRecipe("color-picker",
	ui.RecipeBase(
		// The area and the channel tracks show colours: forced-colours mode keeps
		// them, framed.
		ui.PartStyle(partArea, ui.ForcedColorsKeep(styles.OutlineSolid(), ui.OutlineWidth(1), styles.OutlineColor(value.SystemCanvasText))),
		ui.PartStyle(partChannelTrack, ui.ForcedColorsKeep(styles.OutlineSolid(), ui.OutlineWidth(1), styles.OutlineColor(value.SystemCanvasText))),
		ui.RootStyle(
			styles.InlineGrid(), styles.Gap(2), styles.JustifyItemsStart(), styles.TextSm(),
			styles.Data(styles.SelectorParam("disabled"), styles.Opacity(value.Number(0.6))),
		),
		ui.PartStyle(partLabel, styles.FontMedium(), styles.TextColor(ui.TokenInk)),
		ui.PartStyle(partNativeInput, styles.H(10), styles.W(14), styles.P(1), styles.Border(), styles.BorderColor(ui.TokenEdge), styles.RoundedMd(), styles.BgColor(ui.TokenSurface), styles.CursorPointer(), hiddenWhileHidden),
		ui.PartStyle(partTrigger,
			append(buttonLook, styles.Gap(2), styles.H(10), styles.Px(2), styles.Disabled(styles.CursorNotAllowed()), hiddenWhileHidden)...,
		),
		ui.PartStyle(partTriggerSwatch, append(swatchLook, styles.In(styles.SelectorParam(".gomix-color-picker__controls"), styles.W(8), styles.H(8)))...),
		ui.PartStyle(partValueText, styles.FontMono(), styles.TabularNums()),
		ui.PartStyle(partContent,
			styles.Grid(), styles.Gap(3), styles.P(3), styles.W(64), styles.MaxWFull(),
			styles.Border(), styles.BorderColor(ui.TokenEdge), styles.RoundedLg(), styles.BgColor(ui.TokenSurface), styles.TextColor(ui.TokenInk), styles.ShadowLg(),
			hiddenWhileHidden, closedPopover,
		),
		ui.PartStyle(partArea, styles.Relative(), styles.H(40), styles.RoundedMd(), styles.CursorCrosshair(), styles.TouchNone(), hairline, hairlineColor),
		ui.PartStyle(partAreaThumb, thumbLook...),
		ui.PartStyle(partControls, styles.Flex(), styles.ItemsCenter(), styles.Gap(2)),
		ui.PartStyle(partEyeDropper, append(buttonLook, styles.W(8), styles.H(8), hiddenWhileHidden)...),
		ui.PartStyle(partSliders, styles.Grid(), styles.Gap(2), styles.Grow(), styles.MinW(0)),
		ui.PartStyle(partChannelSlider,
			styles.Relative(), styles.H(3), roundedPill, styles.CursorPointer(), styles.TouchNone(),
			styles.Is(styles.SelectorParam("[data-channel=alpha]"), styles.Bg(checkerboard), styles.BgSize(checkerboardTile)),
			hiddenWhileHidden,
		),
		ui.PartStyle(partChannelTrack, styles.Absolute(), styles.Inset(0), roundedPill, hairline, hairlineColor),
		ui.PartStyle(partChannelThumb, append(thumbLook, styles.TopBy(value.Percent(50)))...),
		ui.PartStyle(partChannels, styles.Flex(), styles.ItemsStart(), styles.Gap(2)),
		ui.PartStyle(partFormatSelect, append(fieldLook, styles.FlexNone(), styles.Px(1), styles.CursorPointer())...),
		ui.PartStyle(partChannelGroup, styles.Flex(), styles.Gap(1), styles.Grow(), styles.MinW(0), hiddenWhileHidden),
		ui.PartStyle(partChannelField, styles.Flex(), styles.FlexColReverse(), styles.ItemsCenter(), styles.Gap(1), styles.Grow(), styles.MinW(0), hiddenWhileHidden),
		ui.PartStyle(partChannelInput, append(fieldLook, styles.WFull(), styles.Px(1), styles.TextCenter(), styles.TabularNums())...),
		ui.PartStyle(partChannelLabel, styles.TextXs(), styles.TextColor(ui.TokenInkSoft)),
		ui.PartStyle(partSwatchGroup, styles.Flex(), styles.FlexWrap(), styles.Gap(2)),
		ui.PartStyle(partSwatchTrigger,
			styles.Flex(), styles.P(0), styles.Border(value.Number(0)), styles.BgTransparent(), styles.RoundedSm(), styles.CursorPointer(),
			styles.FocusVisible(styles.OutlineNone(), focusRing, focusRingColor),
			styles.Is(styles.SelectorParam("[aria-pressed=true]"), focusRing, focusRingColor),
		),
		ui.PartStyle(partSwatch, append(swatchLook, styles.W(6), styles.H(6))...),
	),

	ui.RecipeVariant(ui.KeySize, string(SizeSm), ui.PartStyle(partContent, styles.W(56)), ui.PartStyle(partArea, styles.H(32))),
	ui.RecipeVariant(ui.KeySize, string(SizeMd), ui.PartStyle(partContent, styles.W(64)), ui.PartStyle(partArea, styles.H(40))),
	ui.RecipeVariant(ui.KeySize, string(SizeLg), ui.PartStyle(partContent, styles.W(72)), ui.PartStyle(partArea, styles.H(48))),

	ui.RecipeDefault(ui.KeySize, string(SizeMd)),
)
