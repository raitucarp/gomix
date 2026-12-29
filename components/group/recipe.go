package group

// recipe is the group's default look. Apps can extend it.
var recipe = NewRecipe("group",
	RecipeBase(
		RootStyle(InlineFlex(), ItemsCenter(), Gap(2), Relative()),
		PartStyle(partItem, FocusVisible(Z(1))),
	),

	RecipeVariant(KeyOrientation, string(OrientationVertical), RootStyle(FlexCol(), ItemsStretch())),
	RecipeVariant(keyAttached, "true", RootStyle(Gap(0))),
	RecipeVariant(keyGrow, "true", RootStyle(Flex(), WFull())),
	RecipeVariant(keyItemGrow, "true", PartStyle(partItem, Grow(), Basis(Number(0)))),

	attachedAt(OrientationHorizontal, positionFirst, RoundedENone()),
	attachedAt(OrientationHorizontal, positionMiddle, RoundedNone(), MsBy(ValuePx(-1))),
	attachedAt(OrientationHorizontal, positionLast, RoundedSNone(), MsBy(ValuePx(-1))),
	attachedAt(OrientationVertical, positionFirst, RoundedBNone()),
	attachedAt(OrientationVertical, positionMiddle, RoundedNone(), MtBy(ValuePx(-1))),
	attachedAt(OrientationVertical, positionLast, RoundedTNone(), MtBy(ValuePx(-1))),
)

// attachedAt styles the child at a position in an attached group laid out
// in an orientation: its inner corners are square and it overlaps the
// border of the child before it.
func attachedAt(orientation Orientation, position string, props ...ApplyProp) RecipeOption {
	return RecipeCompound(
		map[VariantKey]string{keyItemAttached: "true", keyItemOrientation: string(orientation), keyItemPosition: position},
		PartStyle(partItem, props...),
	)
}
