package selectbox

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// fieldStyle is the look shared by the native select and the scripted
// picker's button, so the field looks the same whichever is shown.
var fieldStyle = []styles.ApplyProp{
	styles.WFull(), styles.RoundedMd(), styles.Px(3), styles.TextColor(ui.TokenInk), styles.BgColor(ui.TokenSurface), styles.TextStart(),
	styles.CursorPointer(), styles.OutlineNone(), styles.Transition(), styles.Border(), styles.BorderColor(ui.TokenEdge),
	styles.FocusVisible(styles.OutlineSolid(), styles.OutlineOffset(value.Px(-1)), styles.OutlineColor(ui.TokenPaletteHalo)),
	ui.StateDisabled(styles.Opacity(value.Number(0.5)), styles.CursorNotAllowed()),
	ui.StateInvalid(styles.BorderColor(ui.TokenEdgeError)),
}

// hiddenAttribute keeps elements with the hidden attribute hidden, since
// recipe rules would otherwise override the browser's own rule.
var hiddenAttribute = styles.Is(styles.SelectorParam("[hidden]"), styles.Hidden())

// recipe is the select's default look. Apps can extend it.
var recipe = ui.NewRecipe("select",
	ui.RecipeBase(
		ui.RootStyle(styles.Flex(), styles.FlexCol(), styles.Gap(2), styles.WFull()),
		ui.PartStyle(partLabel, styles.TextSm(), styles.FontMedium(), styles.TextColor(ui.TokenInk)),
		ui.PartStyle(partControl, styles.Relative(), styles.WFull()),
		ui.PartStyle(partNative, append(fieldStyle,
			styles.AppearanceBaseSelect(), styles.Flex(), styles.ItemsCenter(), styles.JustifyBetween(), styles.Gap(2),
			styles.In(styles.SelectorParam(`[data-mode="custom"]`), styles.Hidden()),
			styles.SelectPicker(
				styles.AppearanceBaseSelect(), styles.BgColor(ui.TokenSurfaceCard), styles.TextColor(ui.TokenInk), styles.Border(), styles.BorderColor(ui.TokenEdge),
				styles.RoundedMd(), styles.ShadowLg(), styles.P(1), styles.Mt(1),
			),
			styles.SelectPickerIcon(append(pickerIconStyle, styles.TextColor(ui.TokenInkSoft))...),
			openPickerIconStyle,
		)...),
		ui.PartStyle(partNativeOption,
			styles.Px(2), styles.Py(1), styles.RoundedSm(), styles.Gap(2), styles.TextColor(ui.TokenInk),
			styles.Hover(styles.BgColor(ui.TokenSurfaceTint)), styles.Focus(styles.BgColor(ui.TokenSurfaceTint), styles.OutlineNone()),
			styles.Checked(styles.TextColor(ui.TokenPaletteInk), styles.FontMedium()),
			styles.OptionCheckmark(append(checkmarkStyle, styles.TextColor(ui.TokenPaletteInk))...),
			styles.Disabled(styles.Opacity(value.Number(0.5))),
		),
		ui.PartStyle(partTrigger, append(fieldStyle,
			styles.Hidden(), styles.ItemsCenter(), styles.JustifyBetween(), styles.Gap(2),
			styles.In(styles.SelectorParam(`[data-mode="custom"]`), styles.Flex()),
			styles.Aria(styles.SelectorParam("expanded=true"), styles.BorderColor(ui.TokenEdgeStrong)),
		)...),
		ui.PartStyle(partValueText,
			styles.Truncate(), styles.Grow(),
			styles.Data(styles.SelectorParam("placeholder-shown"), styles.TextColor(ui.TokenInkSoft)),
		),
		ui.PartStyle(partIndicator,
			styles.FlexNone(), styles.TextColor(ui.TokenInkSoft), styles.TransitionTransform(),
			styles.In(styles.SelectorParam(`[aria-expanded="true"]`), styles.ScaleY(-100)),
		),
		ui.PartStyle(partClearTrigger,
			styles.Absolute(), styles.Flex(), styles.ItemsCenter(), styles.JustifyCenter(), styles.InsetY(0), styles.End(9),
			styles.Px(1), styles.BgTransparent(), styles.TextColor(ui.TokenInkSoft), styles.CursorPointer(), styles.RoundedSm(),
			styles.Hover(styles.TextColor(ui.TokenInk)),
			styles.FocusVisible(styles.OutlineSolid(), styles.OutlineColor(ui.TokenPaletteHalo)),
			hiddenAttribute,
		),
		ui.PartStyle(partContent,
			styles.InsetAuto(), styles.MinW(48), styles.MaxH(72), styles.OverflowYAuto(), styles.P(1), styles.Mt(1),
			styles.Flex(), styles.FlexCol(), styles.Gap(1),
			styles.BgColor(ui.TokenSurfaceCard), styles.TextColor(ui.TokenInk), styles.Border(), styles.BorderColor(ui.TokenEdge),
			styles.RoundedMd(), styles.ShadowLg(), styles.OutlineNone(),
			styles.Not(styles.SelectorParam(":popover-open"), styles.Hidden()),
		),
		ui.PartStyle(partItem,
			styles.Flex(), styles.ItemsCenter(), styles.Gap(2), styles.Px(2), styles.RoundedSm(), styles.CursorPointer(), styles.SelectNone(),
			ui.StateHighlighted(styles.BgColor(ui.TokenSurfaceTint)),
			ui.StateDisabled(styles.Opacity(value.Number(0.5)), styles.CursorNotAllowed()),
			hiddenAttribute,
		),
		ui.PartStyle(partItemIcon, styles.Flex(), styles.FlexNone(), styles.TextColor(ui.TokenInkSoft)),
		ui.PartStyle(partItemText, styles.Flex(), styles.FlexCol(), styles.Grow()),
		ui.PartStyle(partItemDescription, styles.TextXs(), styles.TextColor(ui.TokenInkSoft)),
		ui.PartStyle(partItemIndicator,
			styles.FlexNone(), styles.Invisible(), styles.TextColor(ui.TokenPaletteInk),
			styles.In(styles.SelectorParam("[data-scope=select][data-part=item][data-selected]"), styles.Visible()),
		),
		ui.PartStyle(partItemGroup, styles.Flex(), styles.FlexCol(), styles.Gap(1), hiddenAttribute),
		ui.PartStyle(partItemGroupLabel, styles.Px(2), styles.Py(1), styles.TextXs(), styles.FontMedium(), styles.TextColor(ui.TokenInkSoft)),
	),

	ui.RecipeVariant(ui.KeyVariant, string(Outline)),
	ui.RecipeVariant(ui.KeyVariant, string(Subtle),
		ui.PartStyle(partNative, styles.BorderColor(ui.TokenSurfaceTint), styles.BgColor(ui.TokenSurfaceTint)),
		ui.PartStyle(partTrigger, styles.BorderColor(ui.TokenSurfaceTint), styles.BgColor(ui.TokenSurfaceTint)),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Ghost),
		ui.PartStyle(partNative, styles.BorderColor(ui.TokenSurface), styles.Hover(styles.BgColor(ui.TokenSurfaceTint))),
		ui.PartStyle(partTrigger, styles.BorderColor(ui.TokenSurface), styles.Hover(styles.BgColor(ui.TokenSurfaceTint)), styles.Aria(styles.SelectorParam("expanded=true"), styles.BgColor(ui.TokenSurfaceTint))),
	),

	ui.RecipeVariant(ui.KeySize, string(SizeXs),
		ui.PartStyle(partNative, styles.H(8), styles.TextXs()),
		ui.PartStyle(partTrigger, styles.H(8), styles.TextXs()),
		ui.PartStyle(partItem, styles.Py(1), styles.TextXs()),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeSm),
		ui.PartStyle(partNative, styles.H(9), styles.TextSm()),
		ui.PartStyle(partTrigger, styles.H(9), styles.TextSm()),
		ui.PartStyle(partItem, styles.Py(1), styles.TextSm()),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeMd),
		ui.PartStyle(partNative, styles.H(10), styles.TextSm()),
		ui.PartStyle(partTrigger, styles.H(10), styles.TextSm()),
		ui.PartStyle(partItem, styles.Py(2), styles.TextSm()),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeLg),
		ui.PartStyle(partNative, styles.H(11), styles.TextBase()),
		ui.PartStyle(partTrigger, styles.H(11), styles.TextBase()),
		ui.PartStyle(partItem, styles.Py(2), styles.TextBase()),
	),

	ui.RecipeDefault(ui.KeyVariant, string(Outline)),
	ui.RecipeDefault(ui.KeySize, string(SizeMd)),
)
