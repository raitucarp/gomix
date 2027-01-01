package pagination

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the pagination's default look. Apps can extend it.
var recipe = ui.NewRecipe("pagination",
	ui.RecipeBase(
		ui.PartStyle(partList, styles.Flex(), styles.FlexWrap(), styles.ItemsCenter(), styles.Gap(1), styles.ListNone(), styles.Ps(0), styles.My(0)),
		ui.PartStyle(partItem, controlStyle...),
		ui.PartStyle(partPrevTrigger, controlStyle...),
		ui.PartStyle(partNextTrigger, controlStyle...),
		ui.PartStyle(partEllipsis, styles.InlineFlex(), styles.ItemsCenter(), styles.JustifyCenter(), styles.TextColor(ui.TokenInkSoft)),
		// The behaviour shows either the page or the ellipsis of each slot.
		ui.PartStyle(partItem, styles.Is(styles.SelectorParam("[hidden]"), styles.Hidden())),
		ui.PartStyle(partEllipsis, styles.Is(styles.SelectorParam("[hidden]"), styles.Hidden())),
		ui.PartStyle(partPageText, styles.Px(2), styles.TextColor(ui.TokenInkSoft), styles.WhitespaceNowrap()),
	),

	ui.RecipeVariant(ui.KeyVariant, string(Solid),
		ui.PartStyle(partItem, ui.StateCurrent(
			styles.BgColor(ui.TokenPaletteFill), styles.TextColor(ui.TokenPaletteOnFill),
			styles.Hover(styles.BgColor(ui.TokenPaletteFillHover)),
		)),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Outline),
		ui.PartStyle(partItem, ui.StateCurrent(styles.BorderColor(ui.TokenEdgeStrong), styles.BgColor(ui.TokenSurface))),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Subtle),
		ui.PartStyle(partItem, ui.StateCurrent(
			styles.BgColor(ui.TokenPaletteSurfaceSoft), styles.TextColor(ui.TokenPaletteInk),
			styles.Hover(styles.BgColor(ui.TokenPaletteSurfaceTint)),
		)),
	),

	ui.RecipeVariant(ui.KeySize, string(SizeSm), sizeStyle(8, 2, styles.TextXs())...),
	ui.RecipeVariant(ui.KeySize, string(SizeMd), sizeStyle(10, 3, styles.TextSm())...),
	ui.RecipeVariant(ui.KeySize, string(SizeLg), sizeStyle(11, 4, styles.TextBase())...),

	ui.RecipeDefault(ui.KeyVariant, string(Outline)),
	ui.RecipeDefault(ui.KeySize, string(SizeMd)),
)

// controlStyle is the look of the page and previous and next controls.
var controlStyle = []styles.ApplyProp{
	styles.InlineFlex(), styles.ItemsCenter(), styles.JustifyCenter(), styles.RoundedMd(),
	styles.FontMedium(), styles.TextColor(ui.TokenInk), styles.NoUnderline(), styles.CursorPointer(), styles.SelectNone(),
	styles.BgTransparent(), styles.Border(), styles.BorderTransparent(),
	styles.TransitionColors(), styles.Duration(150),
	styles.Hover(styles.BgColor(ui.TokenSurfaceTint)),
	styles.FocusVisible(styles.OutlineColor(ui.TokenPaletteHalo)),
	ui.StateDisabled(styles.Opacity(value.Number(0.5)), styles.PointerEventsNone()),
}

// sizeStyle sizes the controls: height and minimum width in spacing units,
// horizontal padding and text size.
func sizeStyle(height int, padding int, text styles.ApplyProp) []ui.PartProps {
	control := []styles.ApplyProp{styles.H(height), styles.MinW(height), styles.Px(padding), text}
	return []ui.PartProps{
		ui.PartStyle(partItem, control...),
		ui.PartStyle(partPrevTrigger, control...),
		ui.PartStyle(partNextTrigger, control...),
		ui.PartStyle(partEllipsis, styles.H(height), styles.MinW(height), text),
		ui.PartStyle(partPageText, text),
	}
}
