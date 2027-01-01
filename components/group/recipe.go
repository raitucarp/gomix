package group

import (
	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the group's default look. Apps can extend it.
var recipe = ui.NewRecipe("group",
	ui.RecipeBase(
		ui.RootStyle(styles.InlineFlex(), styles.ItemsCenter(), styles.Gap(2), styles.Relative()),
		ui.PartStyle(partItem, styles.FocusVisible(styles.Z(1))),
	),

	ui.RecipeVariant(ui.KeyOrientation, string(ui.OrientationVertical), ui.RootStyle(styles.FlexCol(), styles.ItemsStretch())),
	ui.RecipeVariant(keyAttached, "true", ui.RootStyle(styles.Gap(0))),
	ui.RecipeVariant(keyGrow, "true", ui.RootStyle(styles.Flex(), styles.WFull())),
	ui.RecipeVariant(keyItemGrow, "true", ui.PartStyle(partItem, styles.Grow(), styles.Basis(value.Number(0)))),

	attachedAt(ui.OrientationHorizontal, positionFirst, styles.RoundedENone()),
	attachedAt(ui.OrientationHorizontal, positionMiddle, styles.RoundedNone(), styles.MsBy(value.Px(-1))),
	attachedAt(ui.OrientationHorizontal, positionLast, styles.RoundedSNone(), styles.MsBy(value.Px(-1))),
	attachedAt(ui.OrientationVertical, positionFirst, styles.RoundedBNone()),
	attachedAt(ui.OrientationVertical, positionMiddle, styles.RoundedNone(), styles.MtBy(value.Px(-1))),
	attachedAt(ui.OrientationVertical, positionLast, styles.RoundedTNone(), styles.MtBy(value.Px(-1))),
)

// attachedAt styles the child at a position in an attached group laid out
// in an orientation: its inner corners are square and it overlaps the
// border of the child before it.
func attachedAt(orientation behavior.Orientation, position string, props ...styles.ApplyProp) ui.RecipeOption {
	return ui.RecipeCompound(
		map[ui.VariantKey]string{keyItemAttached: "true", keyItemOrientation: string(orientation), keyItemPosition: position},
		ui.PartStyle(partItem, props...),
	)
}
