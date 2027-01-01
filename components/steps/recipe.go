package steps

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the steps' default look. Apps can extend it.
var recipe = ui.NewRecipe("steps",
	ui.RecipeBase(
		ui.RootStyle(styles.Flex(), styles.FlexCol(), styles.Gap(4), styles.WFull()),
		ui.PartStyle(partList, styles.Flex(), styles.ListNone(), styles.Ps(0), styles.My(0)),
		ui.PartStyle(partItem, styles.Flex(), styles.ItemsCenter(), styles.Gap(3), styles.FlexBy(value.Number(1)), styles.Last(styles.FlexNone())),
		ui.PartStyle(partTrigger,
			styles.Flex(), styles.ItemsCenter(), styles.Gap(3), styles.TextStart(), styles.BgTransparent(), styles.Border(value.Number(0)), styles.Ps(0), styles.Pe(0),
			styles.TextColor(ui.TokenInk), styles.RoundedMd(),
			styles.FocusVisible(styles.OutlineColor(ui.TokenPaletteHalo)),
			styles.Is(styles.SelectorParam("button"), styles.CursorPointer()),
		),
		ui.PartStyle(partIndicator,
			styles.Flex(), styles.ItemsCenter(), styles.JustifyCenter(), styles.FlexNone(), styles.RoundedFull(), styles.FontSemibold(),
			styles.SizeBy(indicatorSize), styles.Border(value.Px(2.0)), styles.BorderSolid(), styles.BorderTransparent(),
			styles.TransitionColors(), styles.Duration(200),
		),
		ui.PartStyle(partNumber, styles.Is(styles.SelectorParam("[data-complete] > *"), styles.Hidden())),
		ui.PartStyle(partCheck, styles.Hidden(), styles.Is(styles.SelectorParam("[data-complete] > *"), styles.Block())),
		ui.PartStyle(partText, styles.Flex(), styles.FlexCol()),
		ui.PartStyle(partTitle, styles.FontMedium(), styles.TextColor(ui.TokenInk)),
		ui.PartStyle(partDescription, styles.TextColor(ui.TokenInkSoft)),
		ui.PartStyle(partSeparator, styles.FlexBy(value.Number(1)), styles.RoundedFull(), styles.BgColor(ui.TokenEdge), styles.TransitionColors(), styles.Duration(200)),
		ui.PartStyle(partContent, styles.TextColor(ui.TokenInk)),
		ui.PartStyle(partCompletedContent, styles.TextColor(ui.TokenInk)),
		ui.PartStyle(partPrevTrigger, triggerStyle...),
		ui.PartStyle(partNextTrigger, triggerStyle...),
	),

	ui.RecipeVariant(ui.KeyOrientation, string(ui.OrientationHorizontal),
		ui.PartStyle(partSeparator, styles.HValueBy(value.Px(2.0)), styles.MinW(4)),
	),
	ui.RecipeVariant(ui.KeyOrientation, string(ui.OrientationVertical),
		ui.PartStyle(partList, styles.FlexCol()),
		ui.PartStyle(partItem, styles.FlexCol(), styles.ItemsStart(), styles.Gap(1), styles.FlexNone()),
		ui.PartStyle(partTrigger, styles.ItemsStart()),
		ui.PartStyle(partSeparator,
			styles.FlexNone(), styles.WBy(value.Px(2.0)), styles.MinH(6), styles.Mb(1),
			styles.MsBy(value.Calc(value.Subtract(value.Fraction(indicatorSize, value.Number(2)), value.Px(1.0)))),
		),
	),

	ui.RecipeVariant(ui.KeyVariant, string(Solid),
		ui.PartStyle(partIndicator,
			styles.BorderColor(ui.TokenEdge), styles.BgColor(ui.TokenSurface), styles.TextColor(ui.TokenInkSoft),
			styles.Data(styles.SelectorParam("current"), styles.BorderColor(ui.TokenPaletteFill), styles.BgColor(ui.TokenPaletteSurfaceTint), styles.TextColor(ui.TokenPaletteInk)),
			styles.Data(styles.SelectorParam("complete"), styles.BorderColor(ui.TokenPaletteFill), styles.BgColor(ui.TokenPaletteFill), styles.TextColor(ui.TokenPaletteOnFill)),
		),
		ui.PartStyle(partSeparator, styles.Data(styles.SelectorParam("complete"), styles.BgColor(ui.TokenPaletteFill))),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Subtle),
		ui.PartStyle(partIndicator,
			styles.BgColor(ui.TokenSurfaceTint), styles.TextColor(ui.TokenInkSoft),
			styles.Data(styles.SelectorParam("current"), styles.BgColor(ui.TokenPaletteSurfaceTint), styles.TextColor(ui.TokenPaletteInk)),
			styles.Data(styles.SelectorParam("complete"), styles.BgColor(ui.TokenPaletteSurfaceStrong), styles.TextColor(ui.TokenPaletteInk)),
		),
		ui.PartStyle(partSeparator, styles.Data(styles.SelectorParam("complete"), styles.BgColor(ui.TokenPaletteSurfaceStrong))),
	),

	ui.RecipeVariant(ui.KeySize, string(SizeSm),
		ui.RootStyle(styles.CSSProperty("--"+indicatorSizeName, spacing(8))),
		ui.PartStyle(partIndicator, styles.TextXs()),
		ui.PartStyle(partTitle, styles.TextSm()),
		ui.PartStyle(partDescription, styles.TextXs()),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeMd),
		ui.RootStyle(styles.CSSProperty("--"+indicatorSizeName, spacing(10))),
		ui.PartStyle(partIndicator, styles.TextSm()),
		ui.PartStyle(partTitle, styles.TextSm()),
		ui.PartStyle(partDescription, styles.TextSm()),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeLg),
		ui.RootStyle(styles.CSSProperty("--"+indicatorSizeName, spacing(12))),
		ui.PartStyle(partIndicator, styles.TextBase()),
		ui.PartStyle(partTitle, styles.TextBase()),
		ui.PartStyle(partDescription, styles.TextSm()),
	),

	ui.RecipeDefault(ui.KeyVariant, string(Solid)),
	ui.RecipeDefault(ui.KeySize, string(SizeMd)),
	ui.RecipeDefault(ui.KeyOrientation, string(ui.OrientationHorizontal)),
)

// triggerStyle is the look of the previous and next triggers.
var triggerStyle = []styles.ApplyProp{
	styles.InlineFlex(), styles.ItemsCenter(), styles.JustifyCenter(), styles.Gap(2), styles.H(9), styles.Px(4), styles.RoundedMd(),
	styles.FontMedium(), styles.TextSm(), styles.TextColor(ui.TokenInk), styles.BgColor(ui.TokenSurface), styles.Border(), styles.BorderColor(ui.TokenEdge), styles.CursorPointer(),
	styles.TransitionColors(), styles.Duration(150),
	styles.Hover(styles.BgColor(ui.TokenSurfaceSoft)),
	styles.FocusVisible(styles.OutlineColor(ui.TokenPaletteHalo)),
	ui.StateDisabled(styles.Opacity(value.Number(0.5)), styles.CursorNotAllowed()),
}

// spacing is n steps of the theme's spacing scale, as a CSS value.
func spacing(n int) string {
	return value.Calc(value.Mul(value.Property("spacing"), value.Number(n))).Value()
}
