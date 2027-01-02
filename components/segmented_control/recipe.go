package segmented_control

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// chosenWithoutHighlight selects the chosen item while the sliding
// highlight is not in charge, so it is shaded by CSS alone.
var chosenWithoutHighlight = styles.SelectorParam(".gomix-segmented-control:not([data-animated]) > :has(:checked)")

// recipe is the segmented control's default look.
var recipe = ui.NewRecipe("segmented-control",
	ui.RecipeBase(
		// In forced-colours mode the indicator behind the chosen item takes the
		// highlight colour, as its tint and shadow would vanish.
		ui.PartStyle(partIndicator, ui.ForcedColorsKeep(styles.BgColor(value.SystemHighlight))),
		ui.RootStyle(
			styles.Relative(), styles.InlineFlex(), styles.P(1), styles.Gap(1),
			styles.BgColor(ui.TokenSurfaceTint), styles.RoundedMd(), insetHairline, insetHairlineColor,
			styles.Data(styles.SelectorParam("disabled"), styles.Opacity(value.Number(0.6))),
		),
		ui.PartStyle(partIndicator,
			// physical: the script moves it by the chosen item's offsetLeft.
			styles.Absolute(), styles.Top(0), styles.Left(0), styles.Z(0), styles.RoundedSm(),
			styles.BgColor(ui.TokenSurface), styles.Shadow(raised),
			styles.TransitionTransform(), styles.Duration(200),
			styles.Is(styles.SelectorParam("[hidden]"), styles.Hidden()),
		),
		ui.PartStyle(partItem,
			styles.Relative(), styles.Z(1), styles.Flex(), styles.ItemsCenter(), styles.JustifyCenter(), styles.Gap(2),
			styles.RoundedSm(), styles.FontMedium(), styles.WhitespaceNowrap(), styles.SelectNone(), styles.CursorPointer(),
			styles.TextColor(ui.TokenInkSoft), styles.TransitionColors(),
			styles.Hover(styles.TextColor(ui.TokenInk)),
			styles.Has(styles.SelectorParam(":checked"), styles.TextColor(ui.TokenInk)),
			styles.Is(chosenWithoutHighlight, styles.BgColor(ui.TokenSurface), styles.Shadow(raised)),
			styles.Has(styles.SelectorParam(":focus-visible"), focusRing, focusRingColor),
			styles.Data(styles.SelectorParam("disabled"), styles.Opacity(value.Number(0.5)), styles.CursorNotAllowed(), styles.Hover(styles.TextColor(ui.TokenInkSoft))),
		),
		ui.PartStyle(partInput, styles.SrOnly(), styles.OverflowHidden()), // SrOnly alone emits overflow:overflow
		ui.PartStyle(partItemText, styles.InlineFlex(), styles.ItemsCenter(), styles.Gap(2)),
	),

	ui.RecipeVariant(ui.KeyOrientation, string(ui.OrientationHorizontal), ui.RootStyle(styles.FlexRow())),
	ui.RecipeVariant(ui.KeyOrientation, string(ui.OrientationVertical), ui.RootStyle(styles.FlexCol(), styles.ItemsStretch())),

	ui.RecipeVariant(ui.KeySize, string(SizeXs), ui.PartStyle(partItem, styles.H(6), styles.Px(2), styles.TextXs())),
	ui.RecipeVariant(ui.KeySize, string(SizeSm), ui.PartStyle(partItem, styles.H(8), styles.Px(3), styles.TextSm())),
	ui.RecipeVariant(ui.KeySize, string(SizeMd), ui.PartStyle(partItem, styles.H(9), styles.Px(4), styles.TextSm())),
	ui.RecipeVariant(ui.KeySize, string(SizeLg), ui.PartStyle(partItem, styles.H(10), styles.Px(5), styles.TextBase())),

	ui.RecipeDefault(ui.KeySize, string(SizeMd)),
)
