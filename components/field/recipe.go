package field

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the field's default look. Apps can extend it.
var recipe = ui.NewRecipe("field",
	ui.RecipeBase(
		ui.RootStyle(styles.Flex(), styles.FlexCol(), styles.Gap(2), styles.WFull(), styles.Relative()),
		ui.PartStyle(partLabel,
			styles.InlineFlex(), styles.ItemsCenter(), styles.Gap(1), styles.SelectNone(),
			styles.TextSm(), styles.FontMedium(), styles.TextColor(ui.TokenInk),
			ui.StateDisabled(styles.Opacity(value.Number(0.5))),
		),
		ui.PartStyle(partRequiredIndicator,
			styles.TextColor(ui.TokenInkError),
			styles.Is(styles.SelectorParam("[hidden]"), styles.Hidden()),
		),
		ui.PartStyle(partHelperText, styles.TextXs(), styles.TextColor(ui.TokenInkSoft)),
		ui.PartStyle(partErrorText,
			styles.InlineFlex(), styles.ItemsCenter(), styles.Gap(1),
			styles.TextXs(), styles.FontMedium(), styles.TextColor(ui.TokenInkError),
			styles.Is(styles.SelectorParam("[hidden]"), styles.Hidden()),
		),
		ui.PartStyle(partErrorIcon, styles.FlexNone()),
	),

	ui.RecipeVariant(ui.KeyOrientation, string(ui.OrientationVertical)),
	ui.RecipeVariant(ui.KeyOrientation, string(ui.OrientationHorizontal),
		ui.RootStyle(styles.FlexRow(), styles.FlexWrap(), styles.ItemsCenter(), styles.GapX(4), styles.GapY(2),
			styles.DirectChildren(styles.Grow(), styles.Basis(value.Number(0)), styles.MinW(0)),
		),
		ui.PartStyle(partLabel, styles.FlexNone(), styles.W(32)),
		ui.PartStyle(partHelperText, styles.BasisFull(), styles.Ps(36)),
		ui.PartStyle(partErrorText, styles.BasisFull(), styles.Ps(36)),
	),

	ui.RecipeDefault(ui.KeyOrientation, string(ui.OrientationVertical)),
)
