package treeview

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the tree view's default look. Apps can extend it.
var recipe = ui.NewRecipe("tree-view",
	ui.RecipeBase(
		ui.RootStyle(styles.Flex(), styles.FlexCol(), styles.Gap(2), styles.WFull()),
		ui.PartStyle(partLabel, styles.TextSm(), styles.FontMedium(), styles.TextColor(ui.TokenInkSoft)),
		ui.PartStyle(partTree, styles.Flex(), styles.FlexCol(), styles.ListNone(), styles.P(0), styles.M(0)),
		ui.PartStyle(partItem, styles.OutlineNone(), styles.ListNone()),
		ui.PartStyle(partItemRow,
			styles.Flex(), styles.ItemsCenter(), styles.Gap(1), styles.Px(1), styles.RoundedSm(), styles.CursorPointer(), styles.SelectNone(),
			styles.TextColor(ui.TokenInk), styles.Hover(styles.BgColor(ui.TokenSurfaceTint)),
			ui.StateHighlighted(styles.Outline(value.Px(2)), styles.OutlineSolid(), styles.OutlineOffset(value.Px(-2)), styles.OutlineColor(ui.TokenPaletteHalo)),
			ui.StateDisabled(styles.Opacity(value.Number(0.5)), styles.CursorNotAllowed()),
		),
		ui.PartStyle(partBranchIndicator,
			styles.FlexNone(), styles.TextColor(ui.TokenInkSoft), styles.TransitionTransform(),
			ui.StateOpen(styles.Rotate(90)),
			styles.Is(styles.SelectorParam("[data-leaf]"), styles.Invisible()),
		),
		ui.PartStyle(partItemCheckbox,
			styles.InlineFlex(), styles.FlexNone(), styles.ItemsCenter(), styles.JustifyCenter(), styles.W(4), styles.H(4), styles.RoundedSm(), styles.TextXs(),
			styles.Border(), styles.BorderColor(ui.TokenEdgeStrong), styles.BgColor(ui.TokenSurface), styles.TextColor(ui.TokenPaletteOnFill),
			ui.StateChecked(styles.BgColor(ui.TokenPaletteFill), styles.BorderColor(ui.TokenPaletteFill)),
			ui.StateIndeterminate(styles.BgColor(ui.TokenPaletteFill), styles.BorderColor(ui.TokenPaletteFill)),
		),
		ui.PartStyle(partItemCheckboxCheck, styles.Hidden(), styles.In(styles.SelectorParam("[data-scope=tree-view][data-part=item-checkbox][data-state=checked]"), styles.Block())),
		ui.PartStyle(partItemCheckboxMinus, styles.Hidden(), styles.In(styles.SelectorParam("[data-scope=tree-view][data-part=item-checkbox][data-state=indeterminate]"), styles.Block())),
		ui.PartStyle(partItemIcon, styles.Flex(), styles.FlexNone(), styles.TextColor(ui.TokenInkSoft)),
		ui.PartStyle(partItemText, styles.Grow(), styles.Truncate()),
		ui.PartStyle(partBranchContent,
			styles.Flex(), styles.FlexCol(), styles.ListNone(), styles.M(0), styles.P(0), styles.Ps(4),
			styles.Is(styles.SelectorParam("[hidden]"), styles.Hidden()),
		),
	),

	ui.RecipeVariant(ui.KeyVariant, string(Subtle),
		ui.PartStyle(partItemRow, ui.StateSelected(styles.BgColor(ui.TokenPaletteSurfaceSoft), styles.TextColor(ui.TokenPaletteInk))),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Solid),
		ui.PartStyle(partItemRow, ui.StateSelected(styles.BgColor(ui.TokenPaletteFill), styles.TextColor(ui.TokenPaletteOnFill))),
	),

	ui.RecipeVariant(ui.KeySize, string(SizeXs),
		ui.PartStyle(partItemRow, styles.H(6), styles.TextXs()),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeSm),
		ui.PartStyle(partItemRow, styles.H(7), styles.TextSm()),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeMd),
		ui.PartStyle(partItemRow, styles.H(8), styles.TextSm()),
	),

	ui.RecipeDefault(ui.KeyVariant, string(Subtle)),
	ui.RecipeDefault(ui.KeySize, string(SizeSm)),
)
