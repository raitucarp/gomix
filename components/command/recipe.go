package command

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// hiddenAttribute keeps elements with the hidden attribute hidden, since
// recipe rules would otherwise override the browser's own rule; filtering
// hides commands and groups with it.
var hiddenAttribute = styles.Is(styles.SelectorParam("[hidden]"), styles.Hidden())

// recipe is the command palette's default look. Apps can extend it.
var recipe = ui.NewRecipe("command",
	ui.RecipeBase(
		ui.RootStyle(
			styles.Flex(), styles.FlexCol(), styles.WFull(), styles.OverflowHidden(), styles.RoundedLg(),
			styles.BgColor(ui.TokenSurfaceCard), styles.TextColor(ui.TokenInk),
		),
		ui.PartStyle(partControl,
			styles.Flex(), styles.ItemsCenter(), styles.Gap(2), styles.Px(3), styles.BorderB(), styles.BorderColor(ui.TokenEdge),
		),
		ui.PartStyle(partInputIcon, styles.FlexNone(), styles.TextColor(ui.TokenInkSoft)),
		ui.PartStyle(partInput,
			styles.Grow(), styles.MinW(0), styles.BgTransparent(), styles.TextColor(ui.TokenInk), styles.OutlineNone(), styles.AppearanceNone(),
			styles.Placeholder(styles.TextColor(ui.TokenInkFaint)),
		),
		ui.PartStyle(partList, styles.Flex(), styles.FlexCol(), styles.Gap(1), styles.P(1), styles.OverflowYAuto(), styles.MaxH(80), styles.ScrollPy(1)),
		ui.PartStyle(partItem,
			styles.Flex(), styles.ItemsCenter(), styles.Gap(3), styles.Px(3), styles.RoundedMd(), styles.CursorPointer(), styles.SelectNone(),
			ui.StateHighlighted(styles.BgColor(ui.TokenSurfaceTint)),
			ui.StateDisabled(styles.Opacity(value.Number(0.5)), styles.CursorNotAllowed()),
			hiddenAttribute,
		),
		ui.PartStyle(partItemIcon, styles.Flex(), styles.FlexNone(), styles.TextColor(ui.TokenInkSoft)),
		ui.PartStyle(partItemText, styles.Grow(), styles.Truncate()),
		ui.PartStyle(partItemShortcut,
			styles.Flex(), styles.Gap(1), styles.Ms(4), styles.TextXs(), styles.TextColor(ui.TokenInkSoft), styles.FontMono(),
		),
		ui.PartStyle(partItemGroup, styles.Flex(), styles.FlexCol(), styles.Gap(1), hiddenAttribute),
		ui.PartStyle(partItemGroupLabel, styles.Px(3), styles.Pt(2), styles.Pb(1), styles.TextXs(), styles.FontMedium(), styles.TextColor(ui.TokenInkSoft)),
		ui.PartStyle(partSeparator,
			styles.HPx(), styles.My(1), styles.BgColor(ui.TokenEdge),
			styles.In(styles.SelectorParam("[data-filtering]"), styles.Hidden()),
		),
		ui.PartStyle(partEmpty, styles.Px(3), styles.Py(6), styles.TextCenter(), styles.TextSm(), styles.TextColor(ui.TokenInkSoft), hiddenAttribute),
		ui.PartStyle(partModal,
			styles.WFull(), styles.MaxW2xl(), styles.Mt(24), styles.MxAuto(), styles.P(0), styles.RoundedLg(), styles.ShadowXl(),
			styles.Border(), styles.BorderColor(ui.TokenEdge), styles.BgColor(ui.TokenSurfaceCard), styles.OverflowVisible(),
			styles.Backdrop(styles.BgColor(ui.TokenInk), styles.Opacity(value.Number(0.4))),
		),
		ui.PartStyle(partModalTrigger,
			styles.InlineFlex(), styles.ItemsCenter(), styles.Gap(2), styles.Px(3), styles.H(9), styles.RoundedMd(), styles.TextSm(), styles.CursorPointer(),
			styles.Border(), styles.BorderColor(ui.TokenEdge), styles.BgColor(ui.TokenSurface), styles.TextColor(ui.TokenInkSoft),
			styles.Hover(styles.BgColor(ui.TokenSurfaceTint), styles.TextColor(ui.TokenInk)),
			styles.FocusVisible(styles.OutlineSolid(), styles.OutlineOffset(value.Px(2)), styles.OutlineColor(ui.TokenPaletteHalo)),
		),
	),

	ui.RecipeVariant(ui.KeyVariant, string(Outline),
		ui.RootStyle(styles.Border(), styles.BorderColor(ui.TokenEdge)),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Elevated),
		ui.RootStyle(styles.ShadowLg()),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Plain),
		ui.RootStyle(styles.RoundedNone()),
	),

	ui.RecipeVariant(ui.KeySize, string(SizeSm),
		ui.PartStyle(partControl, styles.H(10)),
		ui.PartStyle(partInput, styles.TextSm()),
		ui.PartStyle(partItem, styles.Py(1), styles.TextSm()),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeMd),
		ui.PartStyle(partControl, styles.H(12)),
		ui.PartStyle(partInput, styles.TextSm()),
		ui.PartStyle(partItem, styles.Py(2), styles.TextSm()),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeLg),
		ui.PartStyle(partControl, styles.H(14)),
		ui.PartStyle(partInput, styles.TextBase()),
		ui.PartStyle(partItem, styles.Py(3), styles.TextBase()),
	),

	ui.RecipeDefault(ui.KeyVariant, string(Outline)),
	ui.RecipeDefault(ui.KeySize, string(SizeMd)),
)
