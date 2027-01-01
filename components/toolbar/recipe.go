package toolbar

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the toolbar's default look. Apps can extend it.
var recipe = ui.NewRecipe("toolbar",
	ui.RecipeBase(
		append(controls(
			styles.InlineFlex(), styles.ItemsCenter(), styles.JustifyCenter(), styles.Gap(2), styles.FlexNone(),
			styles.RoundedMd(), styles.Border(value.Number(0)), styles.BgTransparent(), styles.TextColor(ui.TokenInk),
			styles.FontMedium(), styles.NoUnderline(), styles.CursorPointer(), styles.SelectNone(),
			styles.Hover(styles.BgColor(ui.TokenSurfaceTint)),
			styles.FocusVisible(styles.OutlineColor(ui.TokenPaletteHalo)),
			styles.Aria(styles.SelectorParam("pressed=true"), styles.BgColor(ui.TokenPaletteSurfaceSoft), styles.TextColor(ui.TokenPaletteInk)),
			styles.Disabled(styles.Opacity(value.Number(0.5)), styles.CursorNotAllowed(), styles.BgTransparent()),
		),
			ui.RootStyle(styles.InlineFlex(), styles.FlexWrap(), styles.ItemsCenter(), styles.Gap(1), styles.Px(1), styles.Py(1), styles.RoundedLg()),
			ui.PartStyle(partItem, styles.FocusVisible(styles.OutlineColor(ui.TokenPaletteHalo))),
			ui.PartStyle(partGroup, styles.Flex(), styles.ItemsCenter(), styles.Gap(1)),
			ui.PartStyle(partSeparator, styles.SelfStretch(), styles.FlexNone(), styles.BgColor(ui.TokenEdge)),
		)...,
	),

	ui.RecipeVariant(ui.KeyVariant, string(Outline), ui.RootStyle(styles.Border(), styles.BorderColor(ui.TokenEdge))),
	ui.RecipeVariant(ui.KeyVariant, string(Subtle), ui.RootStyle(styles.BgColor(ui.TokenSurfaceSoft))),
	ui.RecipeVariant(ui.KeyVariant, string(Plain)),

	ui.RecipeVariant(ui.KeySize, string(SizeSm), controls(styles.H(8), styles.MinW(8), styles.Px(2), styles.TextSm())...),
	ui.RecipeVariant(ui.KeySize, string(SizeMd), controls(styles.H(9), styles.MinW(9), styles.Px(3), styles.TextSm())...),
	ui.RecipeVariant(ui.KeySize, string(SizeLg), controls(styles.H(10), styles.MinW(10), styles.Px(4), styles.TextBase())...),

	ui.RecipeVariant(ui.KeyOrientation, string(ui.OrientationHorizontal),
		ui.PartStyle(partSeparator, styles.WPx(), styles.My(1)),
	),
	ui.RecipeVariant(ui.KeyOrientation, string(ui.OrientationVertical),
		ui.RootStyle(styles.FlexCol(), styles.ItemsStretch()),
		ui.PartStyle(partGroup, styles.FlexCol(), styles.ItemsStretch()),
		ui.PartStyle(partSeparator, styles.HPx(), styles.Mx(1)),
	),

	ui.RecipeDefault(ui.KeyVariant, string(Outline)),
	ui.RecipeDefault(ui.KeySize, string(SizeMd)),
	ui.RecipeDefault(ui.KeyOrientation, string(ui.OrientationHorizontal)),
)

// controls styles the toolbar's buttons and links alike.
func controls(props ...styles.ApplyProp) []ui.PartProps {
	return []ui.PartProps{ui.PartStyle(partButton, props...), ui.PartStyle(partLink, props...)}
}
