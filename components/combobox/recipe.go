package combobox

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// hiddenAttribute keeps elements with the hidden attribute hidden, since
// recipe rules would otherwise override the browser's own rule; filtering
// hides options and groups with it.
var hiddenAttribute = styles.Is(styles.SelectorParam("[hidden]"), styles.Hidden())

// buttonStyle is the look of the clear and open buttons inside the input.
var buttonStyle = []styles.ApplyProp{
	styles.Flex(), styles.ItemsCenter(), styles.JustifyCenter(), styles.Px(1), styles.RoundedSm(), styles.CursorPointer(), styles.BgTransparent(),
	styles.TextColor(ui.TokenInkSoft), styles.Hover(styles.TextColor(ui.TokenInk)),
	hiddenAttribute,
}

// recipe is the combobox's default look. Apps can extend it.
var recipe = ui.NewRecipe("combobox",
	ui.RecipeBase(
		ui.RootStyle(styles.Flex(), styles.FlexCol(), styles.Gap(2), styles.WFull()),
		ui.PartStyle(partLabel, styles.TextSm(), styles.FontMedium(), styles.TextColor(ui.TokenInk)),
		ui.PartStyle(partControl, styles.Relative(), styles.Flex(), styles.ItemsCenter(), styles.WFull()),
		ui.PartStyle(partInput,
			styles.WFull(), styles.Ps(3), styles.Pe(16), styles.RoundedMd(), styles.TextColor(ui.TokenInk), styles.BgColor(ui.TokenSurface), styles.OutlineNone(), styles.Transition(),
			styles.Placeholder(styles.TextColor(ui.TokenInkFaint)),
			styles.FocusVisible(styles.OutlineSolid(), styles.OutlineOffset(value.Px(-1)), styles.OutlineColor(ui.TokenPaletteHalo)),
			ui.StateDisabled(styles.Opacity(value.Number(0.5)), styles.CursorNotAllowed()),
			ui.StateInvalid(styles.BorderColor(ui.TokenEdgeError)),
		),
		ui.PartStyle(partClearTrigger, append(buttonStyle, styles.Absolute(), styles.InsetY(0), styles.End(8))...),
		ui.PartStyle(partTrigger, append(buttonStyle, styles.Absolute(), styles.InsetY(0), styles.End(2),
			styles.In(styles.SelectorParam(`[aria-expanded="true"]`), styles.Rotate(180)),
		)...),
		ui.PartStyle(partContent,
			styles.InsetAuto(), styles.MinW(48), styles.MaxH(72), styles.OverflowYAuto(), styles.P(1), styles.Mt(1),
			styles.BgColor(ui.TokenSurfaceCard), styles.TextColor(ui.TokenInk), styles.Border(), styles.BorderColor(ui.TokenEdge),
			styles.RoundedMd(), styles.ShadowLg(),
			styles.Not(styles.SelectorParam(":popover-open"), styles.Hidden()),
		),
		ui.PartStyle(partList, styles.Flex(), styles.FlexCol(), styles.Gap(1)),
		ui.PartStyle(partItems, styles.Flex(), styles.FlexCol(), styles.Gap(1)),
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
			styles.In(styles.SelectorParam("[data-scope=combobox][data-part=item][data-selected]"), styles.Visible()),
		),
		ui.PartStyle(partItemGroup, styles.Flex(), styles.FlexCol(), styles.Gap(1), hiddenAttribute),
		ui.PartStyle(partItemGroupLabel, styles.Px(2), styles.Py(1), styles.TextXs(), styles.FontMedium(), styles.TextColor(ui.TokenInkSoft)),
		ui.PartStyle(partCreate,
			styles.Flex(), styles.ItemsCenter(), styles.Gap(2), styles.Px(2), styles.RoundedSm(), styles.CursorPointer(), styles.TextColor(ui.TokenPaletteInk),
			ui.StateHighlighted(styles.BgColor(ui.TokenPaletteSurfaceSoft)),
			hiddenAttribute,
		),
		ui.PartStyle(partEmpty, styles.Px(2), styles.Py(2), styles.TextSm(), styles.TextColor(ui.TokenInkSoft), hiddenAttribute),
	),

	ui.RecipeVariant(ui.KeyVariant, string(Outline),
		ui.PartStyle(partInput, styles.Border(), styles.BorderColor(ui.TokenEdge)),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Subtle),
		ui.PartStyle(partInput, styles.Border(), styles.BorderColor(ui.TokenSurfaceTint), styles.BgColor(ui.TokenSurfaceTint)),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Flushed),
		ui.PartStyle(partInput,
			styles.BorderB(), styles.BorderColor(ui.TokenEdge), styles.RoundedNone(), styles.Ps(0), styles.BgColor(ui.TokenSurface),
			styles.FocusVisible(styles.OutlineNone(), styles.BorderColor(ui.TokenPaletteHalo)),
		),
	),

	ui.RecipeVariant(ui.KeySize, string(SizeXs),
		ui.PartStyle(partInput, styles.H(8), styles.TextXs()),
		ui.PartStyle(partItem, styles.Py(1), styles.TextXs()),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeSm),
		ui.PartStyle(partInput, styles.H(9), styles.TextSm()),
		ui.PartStyle(partItem, styles.Py(1), styles.TextSm()),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeMd),
		ui.PartStyle(partInput, styles.H(10), styles.TextSm()),
		ui.PartStyle(partItem, styles.Py(2), styles.TextSm()),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeLg),
		ui.PartStyle(partInput, styles.H(11), styles.TextBase()),
		ui.PartStyle(partItem, styles.Py(2), styles.TextBase()),
	),

	ui.RecipeDefault(ui.KeyVariant, string(Outline)),
	ui.RecipeDefault(ui.KeySize, string(SizeMd)),
)
