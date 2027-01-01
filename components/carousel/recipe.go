package carousel

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the carousel's default look. Apps can extend it.
//
// Each slide is as wide as the container, less the gaps, shared between
// the slides of a page.
var recipe = ui.NewRecipe("carousel",
	ui.RecipeBase(
		ui.RootStyle(
			styles.CSSProperty("--"+slidesPerPageName, "1"),
			styles.CSSProperty("--"+spacingName, spacing(4)),
			styles.Flex(), styles.FlexCol(), styles.Gap(3), styles.WFull(), styles.MinW(0),
		),
		ui.PartStyle(partItemGroup,
			styles.Relative(), styles.Flex(), styles.GapBy(spacingValue), styles.OverflowXAuto(), styles.SnapX(), styles.SnapMandatory(), styles.ScrollSmooth(),
			styles.CSSProperty("scrollbar-width", "none"), styles.RoundedLg(), styles.OverscrollXContain(),
			styles.FocusVisible(styles.OutlineColor(ui.TokenPaletteHalo)),
			styles.MotionReduce(styles.ScrollAuto()),
		),
		ui.PartStyle(partItem, styles.FlexNone(), styles.SnapStart(), styles.SnapAlways(), styles.MinW(0), styles.WBy(slideWidth)),
		ui.PartStyle(partControl, styles.Flex(), styles.ItemsCenter(), styles.JustifyCenter(), styles.Gap(2)),
		ui.PartStyle(partIndicatorGroup, styles.Flex(), styles.ItemsCenter(), styles.Gap(2), styles.Is(styles.SelectorParam("[hidden]"), styles.Hidden())),
		ui.PartStyle(partIndicator,
			styles.Size(2), styles.RoundedFull(), styles.Border(value.Number(0)), styles.Ps(0), styles.Pe(0), styles.CursorPointer(), styles.BgColor(ui.TokenEdgeStrong),
			styles.TransitionAll(), styles.Duration(200),
			styles.Hover(styles.BgColor(ui.TokenInkFaint)),
			styles.FocusVisible(styles.OutlineColor(ui.TokenPaletteHalo)),
			ui.StateCurrent(styles.BgColor(ui.TokenPaletteFill), styles.WBy(value.Rem(1.5))),
			styles.MotionReduce(styles.TransitionNone()),
		),
		ui.PartStyle(partPrevTrigger, triggerStyle...),
		ui.PartStyle(partNextTrigger, triggerStyle...),
		ui.PartStyle(partAutoplayTrigger, triggerStyle...),
		ui.PartStyle(partAutoplayGlyph, styles.Is(styles.SelectorParam("[hidden]"), styles.Hidden())),
	),

	ui.RecipeVariant(ui.KeyOrientation, string(ui.OrientationVertical),
		ui.PartStyle(partItemGroup, styles.FlexCol(), styles.OverflowXHidden(), styles.OverflowYAuto(), styles.SnapY(), styles.FlexBy(value.Number(1)), styles.MinH(0)),
		ui.PartStyle(partItem, styles.WFull(), styles.HValueBy(slideWidth)),
	),

	ui.RecipeDefault(ui.KeyOrientation, string(ui.OrientationHorizontal)),
)

// triggerStyle is the look of the round previous, next and pause buttons.
var triggerStyle = []styles.ApplyProp{
	styles.InlineFlex(), styles.ItemsCenter(), styles.JustifyCenter(), styles.Size(8), styles.RoundedFull(), styles.FlexNone(),
	styles.TextColor(ui.TokenInk), styles.BgColor(ui.TokenSurface), styles.Border(), styles.BorderColor(ui.TokenEdge), styles.CursorPointer(),
	styles.TransitionColors(), styles.Duration(150),
	styles.Hover(styles.BgColor(ui.TokenSurfaceSoft)),
	styles.FocusVisible(styles.OutlineColor(ui.TokenPaletteHalo)),
	ui.StateDisabled(styles.Opacity(value.Number(0.4)), styles.CursorNotAllowed()),
}

var (
	// spacingValue is the space between slides.
	spacingValue = value.Property(spacingName)
	// slideWidth is a slide's share of the container:
	// (100% - (slides - 1) × spacing) / slides.
	slideWidth = value.Calc(value.Fraction(
		value.Calc(value.Subtract(value.Percent(100), value.Mul(value.Calc(value.Subtract(value.Property(slidesPerPageName), value.Number(1))), spacingValue))),
		value.Property(slidesPerPageName),
	))
)

// spacing is steps of the theme's spacing scale, as a CSS value.
func spacing(steps int) string {
	return value.Calc(value.Mul(value.Property("spacing"), value.Number(steps))).Value()
}
