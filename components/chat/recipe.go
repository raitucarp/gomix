package chat

// recipe is the chat's default look: its frame, header, log and day
// dividers. Apps can extend it.
var recipe = NewRecipe("chat",
	RecipeBase(
		RootStyle(
			Flex(), FlexCol(), MinH(0), MinW(0), OverflowHidden(), RoundedXl(),
			BgColor(TokenSurface), TextColor(TokenInk),
		),
		PartStyle(partHeader,
			Flex(), FlexNone(), ItemsCenter(), Gap(3), Px(4), Py(3),
			BorderB(), BorderColor(TokenEdge), FontSemibold(),
		),
		PartStyle(partLog,
			Flex(), FlexCol(), Gap(4), Grow(), MinH(0), CssP(4),
			OverflowYAuto(), OverscrollContain(),
			FocusVisible(OutlineSolid(), OutlineWidth(2), OutlineColor(TokenHalo), OutlineOffset(Number(-2))),
		),
		PartStyle(partDivider,
			Flex(), ItemsCenter(), Gap(3), TextXs(), FontMedium(), TextColor(TokenInkSoft),
		),
		PartStyle(partDividerLine, Grow(), H(0), BorderT(), BorderColor(TokenEdge)),
		PartStyle(partDividerLabel, FlexNone()),
	),

	RecipeVariant(KeyVariant, string(Outline),
		RootStyle(Border(), BorderColor(TokenEdge)),
	),
	RecipeVariant(KeyVariant, string(Elevated),
		RootStyle(BgColor(TokenSurfaceCard), ShadowMd()),
	),
	RecipeVariant(KeyVariant, string(Borderless),
		RootStyle(RoundedNone()),
	),

	RecipeDefault(KeyVariant, string(Outline)),
)
