package menu

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the menu's default look. Apps can extend it.
//
// Each list's positioner is the popover element, with padding that keeps
// the panel clear of its trigger; the content part inside it is the
// panel.
var recipe = ui.NewRecipe("menu",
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
			styles.Border(value.Number(0)), styles.P(1), styles.BgTransparent(), styles.TextColor(ui.TokenInk), styles.OverflowVisible(), styles.InsetAuto(),
			styles.TransitionOpacity(), styles.Duration(100),
			styles.Starting(styles.Open(styles.Opacity(value.Number(0)))),
		),
		ui.PartStyle(partContent,
			styles.Flex(), styles.FlexCol(), styles.MinW(40), styles.P(1),
			styles.BgColor(ui.TokenSurfaceCard), styles.Border(), styles.BorderColor(ui.TokenEdge), styles.RoundedMd(), styles.ShadowLg(),
		),
		ui.PartStyle(partItem, itemLook()...),
		ui.PartStyle(partTriggerItem, itemLook()...),
		ui.PartStyle(partItem,
			styles.Data(styles.SelectorParam("danger"), styles.TextColor(ui.TokenInkError), styles.Focus(styles.BgColor(ui.TokenSurfaceError), styles.TextColor(ui.TokenInkError))),
		),
		ui.PartStyle(partItemCommand, styles.MsAuto(), styles.Ps(4), styles.TextXs(), styles.TextColor(ui.TokenInkSoft), styles.TrackingWide()),
		ui.PartStyle(partItemIndicator,
			styles.InlineFlex(), styles.ItemsCenter(), styles.JustifyCenter(), styles.W(4), styles.H(4), styles.FlexNone(), styles.Invisible(),
			styles.In(styles.SelectorParam("[data-scope=menu][aria-checked=true]"), styles.Visible()),
		),
		ui.PartStyle(partTriggerItem, styles.Open(styles.BgColor(ui.TokenSurfaceTint))),
		ui.PartStyle(partItemGroup, styles.Flex(), styles.FlexCol()),
		ui.PartStyle(partRadioItemGroup, styles.Flex(), styles.FlexCol()),
		ui.PartStyle(partItemGroupLabel, styles.Px(2), styles.Py(2), styles.TextXs(), styles.FontSemibold(), styles.TextColor(ui.TokenInkSoft)),
		ui.PartStyle(partSeparator, styles.H(0), styles.My(1), styles.Border(value.Number(0)), styles.BorderT(), styles.BorderColor(ui.TokenEdgeFaint)),
		ui.PartStyle(partSubmenu, styles.Contents()),
	),

	ui.RecipeVariant(ui.KeyVariant, string(Subtle),
		ui.PartStyle(partItem, styles.Focus(styles.BgColor(ui.TokenSurfaceTint))),
		ui.PartStyle(partTriggerItem, styles.Focus(styles.BgColor(ui.TokenSurfaceTint))),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Solid),
		ui.PartStyle(partItem, styles.Focus(styles.BgColor(ui.TokenPaletteFill), styles.TextColor(ui.TokenPaletteOnFill))),
		ui.PartStyle(partTriggerItem, styles.Focus(styles.BgColor(ui.TokenPaletteFill), styles.TextColor(ui.TokenPaletteOnFill))),
	),

	ui.RecipeVariant(ui.KeySize, string(SizeSm),
		ui.PartStyle(partItem, styles.MinH(7), styles.Py(1), styles.TextXs()),
		ui.PartStyle(partTriggerItem, styles.MinH(7), styles.Py(1), styles.TextXs()),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeMd),
		ui.PartStyle(partItem, styles.MinH(8), styles.Py(2), styles.TextSm()),
		ui.PartStyle(partTriggerItem, styles.MinH(8), styles.Py(2), styles.TextSm()),
	),

	ui.RecipeDefault(ui.KeyVariant, string(Subtle)),
	ui.RecipeDefault(ui.KeySize, string(SizeMd)),
)

// itemLook is how every kind of item looks.
func itemLook() []styles.ApplyProp {
	return []styles.ApplyProp{
		styles.Flex(), styles.ItemsCenter(), styles.Gap(2), styles.WFull(), styles.Px(2), styles.RoundedSm(),
		styles.Border(value.Number(0)), styles.BgTransparent(), styles.TextColor(ui.TokenInk), styles.TextStart(), styles.NoUnderline(),
		styles.CursorPointer(), styles.SelectNone(), styles.OutlineNone(),
		ui.StateDisabled(styles.Opacity(value.Number(0.5)), styles.CursorNotAllowed()),
	}
}
