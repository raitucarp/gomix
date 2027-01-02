package tabs

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the tabs' default look. Apps can extend it.
var recipe = ui.NewRecipe("tabs",
	ui.RecipeBase(
		// In forced-colours mode the indicator under the selected tab takes the
		// highlight colour, as its tint would vanish.
		ui.PartStyle(partIndicator, ui.ForcedColorsKeep(styles.BgColor(value.SystemHighlight))),
		ui.RootStyle(styles.Flex(), styles.FlexCol(), styles.WFull()),
		ui.PartStyle(partList, styles.Relative(), styles.Flex(), styles.Isolate()),
		ui.PartStyle(partTrigger,
			styles.Relative(), styles.Z(1), styles.Flex(), styles.ItemsCenter(), styles.Gap(2), styles.FlexNone(),
			styles.FontMedium(), styles.WhitespaceNowrap(), styles.CursorPointer(), styles.SelectNone(),
			styles.TextColor(ui.TokenInkSoft), styles.BgTransparent(), styles.Border(value.Number(0)),
			styles.TransitionColors(), styles.Duration(150),
			styles.Hover(styles.TextColor(ui.TokenInk)),
			styles.FocusVisible(styles.OutlineColor(ui.TokenPaletteHalo)),
			ui.StateSelected(styles.TextColor(ui.TokenInk)),
			ui.StateDisabled(styles.CursorNotAllowed(), styles.Opacity(value.Number(0.5))),
		),
		ui.PartStyle(partIndicator,
			// physical: the script moves it by the selected tab's offsetLeft.
			styles.Absolute(), styles.Top(0), styles.Left(0), styles.Z(0), styles.RoundedMd(), styles.BgColor(ui.TokenSurfaceTint),
			styles.Opacity(value.Number(0)), styles.PointerEventsNone(),
			styles.TransitionAll(), styles.Duration(200),
			styles.Data(styles.SelectorParam("ready"), styles.Opacity(value.Number(1))),
			styles.MotionReduce(styles.TransitionNone()),
		),
		ui.PartStyle(partContent,
			styles.Pt(4), styles.TextColor(ui.TokenInk),
			styles.FocusVisible(styles.OutlineColor(ui.TokenPaletteHalo)),
		),
	),

	ui.RecipeVariant(ui.KeyOrientation, string(ui.OrientationVertical),
		ui.RootStyle(styles.FlexRow()),
		ui.PartStyle(partList, styles.FlexCol(), styles.FlexNone()),
		ui.PartStyle(partTrigger, styles.JustifyStart()),
		ui.PartStyle(partContent, styles.Pt(0), styles.Ps(4), styles.Grow()),
	),

	ui.RecipeVariant(keyFitted, "true",
		ui.PartStyle(partTrigger, styles.FlexBy(value.Number(1)), styles.JustifyCenter()),
	),

	ui.RecipeVariant(ui.KeyVariant, string(Line),
		ui.PartStyle(partList, styles.BorderB(), styles.BorderColor(ui.TokenEdge)),
		ui.PartStyle(partTrigger,
			styles.BorderB(value.Px(2.0)), styles.BorderSolid(), styles.BorderTransparent(), styles.MbBy(value.Px(-1)),
			ui.StateSelected(styles.BorderColor(ui.TokenPaletteFill)),
		),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Subtle),
		ui.PartStyle(partList, styles.Gap(1)),
		ui.PartStyle(partTrigger, styles.RoundedMd(),
			ui.StateSelected(styles.BgColor(ui.TokenPaletteSurfaceSoft), styles.TextColor(ui.TokenPaletteInk)),
		),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Enclosed),
		ui.PartStyle(partList, styles.BgColor(ui.TokenSurfaceTint), styles.P(1), styles.RoundedLg(), styles.Gap(1), styles.WFit()),
		ui.PartStyle(partTrigger, styles.RoundedMd(), styles.JustifyCenter(),
			ui.StateSelected(styles.BgColor(ui.TokenSurface), styles.TextColor(ui.TokenPaletteInk), styles.ShadowSm()),
		),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Outline),
		ui.PartStyle(partList, styles.BorderB(), styles.BorderColor(ui.TokenEdge)),
		ui.PartStyle(partTrigger,
			styles.Border(), styles.BorderTransparent(), styles.RoundedTMd(), styles.MbBy(value.Px(-1)),
			ui.StateSelected(styles.BorderColor(ui.TokenEdge), styles.BorderB(value.Number(0)), styles.BgColor(ui.TokenSurface), styles.TextColor(ui.TokenPaletteInk)),
		),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Plain),
		ui.PartStyle(partTrigger, styles.RoundedMd(),
			ui.StateSelected(styles.TextColor(ui.TokenPaletteInk)),
		),
	),

	ui.RecipeCompound(map[ui.VariantKey]string{ui.KeyVariant: string(Line), ui.KeyOrientation: string(ui.OrientationVertical)},
		ui.PartStyle(partList, styles.BorderB(value.Number(0)), styles.BorderE()),
		ui.PartStyle(partTrigger, styles.BorderB(value.Number(0)), styles.BorderE(value.Px(2.0)), styles.MbBy(value.Number(0)), styles.MeBy(value.Px(-1))),
	),
	ui.RecipeCompound(map[ui.VariantKey]string{ui.KeyVariant: string(Outline), ui.KeyOrientation: string(ui.OrientationVertical)},
		ui.PartStyle(partList, styles.BorderB(value.Number(0)), styles.BorderE()),
		ui.PartStyle(partTrigger, styles.RoundedNone(), styles.RoundedSMd(), styles.MbBy(value.Number(0)), styles.MeBy(value.Px(-1)),
			ui.StateSelected(styles.BorderB(), styles.BorderE(value.Number(0))),
		),
	),

	// After the looks, so its tabs stay off the list's bottom line in
	// every one of them.
	ui.RecipeVariant(keyScrollable, "true",
		ui.PartStyle(partList, styles.MaxWFull(), styles.OverflowXAuto(), styles.OverflowYHidden(), styles.ScrollbarNone()),
		ui.PartStyle(partTrigger, styles.MbBy(value.Number(0))),
	),

	ui.RecipeVariant(ui.KeySize, string(SizeSm),
		ui.PartStyle(partTrigger, styles.H(8), styles.Px(3), styles.TextSm()),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeMd),
		ui.PartStyle(partTrigger, styles.H(10), styles.Px(4), styles.TextSm()),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeLg),
		ui.PartStyle(partTrigger, styles.H(11), styles.Px(5), styles.TextBase()),
	),

	ui.RecipeDefault(ui.KeyVariant, string(Line)),
	ui.RecipeDefault(ui.KeySize, string(SizeMd)),
	ui.RecipeDefault(ui.KeyOrientation, string(ui.OrientationHorizontal)),
)
