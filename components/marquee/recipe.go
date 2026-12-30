package marquee

// recipe is the marquee's default layout. Its motion is in
// animations/marquee.css. Apps can extend it.
var recipe = NewRecipe("marquee",
	RecipeBase(
		RootStyle(Relative(), WFull(), MaxWFull(), MinW(0)),
		PartStyle(partViewport, Flex(), WFull(), MinW(0), OverflowHidden(), MotionReduce(OverflowAuto())),
		PartStyle(partContent, Flex(), FlexNone(), MinWMax()),
		PartStyle(partGroup, Flex(), FlexNone(), ItemsCenter(),
			CssData(SelectorParam("clone"), MotionReduce(Hidden())),
		),
		PartStyle(partItem, Flex(), FlexNone(), ItemsCenter()),
	),

	RecipeVariant(KeyOrientation, string(OrientationHorizontal),
		PartStyle(partContent, FlexRow()),
		PartStyle(partGroup, FlexRow()),
	),
	RecipeVariant(KeyOrientation, string(OrientationVertical),
		PartStyle(partViewport, FlexCol(), H(64)),
		PartStyle(partContent, FlexCol(), MinWAuto(), WFull()),
		PartStyle(partGroup, FlexCol()),
	),

	RecipeVariant(keySpacing, string(SpacingSm), PartStyle(partGroup, Gap(2))),
	RecipeVariant(keySpacing, string(SpacingMd), PartStyle(partGroup, Gap(4))),
	RecipeVariant(keySpacing, string(SpacingLg), PartStyle(partGroup, Gap(8))),
	RecipeVariant(keySpacing, string(SpacingXl), PartStyle(partGroup, Gap(12))),

	// Each copy ends with the same space as between items, so the second
	// copy follows the first at an even distance.
	RecipeCompound(map[VariantKey]string{KeyOrientation: string(OrientationHorizontal), keySpacing: string(SpacingSm)}, PartStyle(partGroup, Pe(2))),
	RecipeCompound(map[VariantKey]string{KeyOrientation: string(OrientationHorizontal), keySpacing: string(SpacingMd)}, PartStyle(partGroup, Pe(4))),
	RecipeCompound(map[VariantKey]string{KeyOrientation: string(OrientationHorizontal), keySpacing: string(SpacingLg)}, PartStyle(partGroup, Pe(8))),
	RecipeCompound(map[VariantKey]string{KeyOrientation: string(OrientationHorizontal), keySpacing: string(SpacingXl)}, PartStyle(partGroup, Pe(12))),
	RecipeCompound(map[VariantKey]string{KeyOrientation: string(OrientationVertical), keySpacing: string(SpacingSm)}, PartStyle(partGroup, Pb(2))),
	RecipeCompound(map[VariantKey]string{KeyOrientation: string(OrientationVertical), keySpacing: string(SpacingMd)}, PartStyle(partGroup, Pb(4))),
	RecipeCompound(map[VariantKey]string{KeyOrientation: string(OrientationVertical), keySpacing: string(SpacingLg)}, PartStyle(partGroup, Pb(8))),
	RecipeCompound(map[VariantKey]string{KeyOrientation: string(OrientationVertical), keySpacing: string(SpacingXl)}, PartStyle(partGroup, Pb(12))),

	// These keys only reach the parts, where animations/marquee.css reads
	// them.
	RecipeVariant(keyReverse, on),
	RecipeVariant(keyPaused, on),
	RecipeVariant(keyEdges, on),

	RecipeDefault(KeyOrientation, string(OrientationHorizontal)),
	RecipeDefault(keySpacing, string(SpacingMd)),
)
