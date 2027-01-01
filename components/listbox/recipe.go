package listbox

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the listbox's default look. Apps can extend it.
var recipe = ui.NewRecipe("listbox",
	ui.RecipeBase(
		ui.RootStyle(styles.Flex(), styles.FlexCol(), styles.Gap(2), styles.WFull()),
		ui.PartStyle(partLabel, styles.TextSm(), styles.FontMedium(), styles.TextColor(ui.TokenInk)),
		ui.PartStyle(partContent,
			styles.Flex(), styles.FlexCol(), styles.Gap(1), styles.P(1), styles.OverflowYAuto(), styles.OutlineNone(),
			styles.FocusVisible(styles.Outline(value.Px(2)), styles.OutlineSolid(), styles.OutlineOffset(value.Px(2)), styles.OutlineColor(ui.TokenPaletteHalo)),
			styles.Aria(styles.SelectorParam("orientation=horizontal"), styles.FlexRow()),
			styles.Data(styles.SelectorParam("layout=grid"), styles.Grid()),
		),
		ui.PartStyle(partItem,
			styles.Flex(), styles.ItemsCenter(), styles.Gap(2), styles.Px(2), styles.RoundedMd(), styles.CursorPointer(), styles.SelectNone(),
			styles.TextColor(ui.TokenInk),
			ui.StateHighlighted(styles.BgColor(ui.TokenSurfaceTint)),
			ui.StateDisabled(styles.Opacity(value.Number(0.5)), styles.CursorNotAllowed()),
		),
		ui.PartStyle(partItemIcon, styles.Flex(), styles.FlexNone(), styles.TextColor(ui.TokenInkSoft)),
		ui.PartStyle(partItemText, styles.Flex(), styles.FlexCol(), styles.Grow()),
		ui.PartStyle(partItemDescription, styles.TextXs(), styles.TextColor(ui.TokenInkSoft)),
		ui.PartStyle(partItemIndicator,
			styles.FlexNone(), styles.Invisible(), styles.TextColor(ui.TokenPaletteInk),
			styles.In(styles.SelectorParam("[data-scope=listbox][data-part=item][data-selected]"), styles.Visible()),
		),
		ui.PartStyle(partItemGroup, styles.Flex(), styles.FlexCol(), styles.Gap(1)),
		ui.PartStyle(partItemGroupLabel, styles.Px(2), styles.Py(2), styles.TextXs(), styles.FontMedium(), styles.TextColor(ui.TokenInkSoft)),
	),

	ui.RecipeVariant(ui.KeyVariant, string(Subtle),
		ui.PartStyle(partContent, styles.BgColor(ui.TokenSurfaceCard), styles.Border(), styles.BorderColor(ui.TokenEdge), styles.RoundedLg()),
		ui.PartStyle(partItem, ui.StateSelected(styles.BgColor(ui.TokenPaletteSurfaceSoft), styles.TextColor(ui.TokenPaletteInk))),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Solid),
		ui.PartStyle(partContent, styles.BgColor(ui.TokenSurfaceCard), styles.Border(), styles.BorderColor(ui.TokenEdge), styles.RoundedLg()),
		ui.PartStyle(partItem, ui.StateSelected(styles.BgColor(ui.TokenPaletteFill), styles.TextColor(ui.TokenPaletteOnFill))),
		ui.PartStyle(partItemIndicator, styles.In(styles.SelectorParam("[data-scope=listbox][data-part=item][data-selected]"), styles.TextColor(ui.TokenPaletteOnFill))),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Plain),
		ui.PartStyle(partItem, ui.StateSelected(styles.FontSemibold(), styles.TextColor(ui.TokenPaletteInk))),
	),

	ui.RecipeVariant(ui.KeySize, string(SizeSm),
		ui.PartStyle(partItem, styles.Py(1), styles.TextSm()),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeMd),
		ui.PartStyle(partItem, styles.Py(2), styles.TextSm()),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeLg),
		ui.PartStyle(partItem, styles.Py(2), styles.Px(3), styles.TextBase()),
	),

	ui.RecipeDefault(ui.KeyVariant, string(Subtle)),
	ui.RecipeDefault(ui.KeySize, string(SizeMd)),
)
