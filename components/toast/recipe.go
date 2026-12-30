package toast

// recipe is the look of toasts and their toaster. Apps can extend it.
var recipe = NewRecipe("toast",
	RecipeBase(
		PartStyle(partGroup,
			Fixed(), Z(100), Flex(), FlexCol(), Gap(3), CssP(4),
			BoxBorder(), WFull(), MaxWBy(Rem(26)), PointerEventsNone(), OutlineNone(),
		),
		RootStyle(
			Flex(), ItemsStart(), Gap(3), CssP(4), PointerEventsAuto(),
			RoundedLg(), Border(), BorderSolid(), BorderColor(TokenBorder),
			BgColor(TokenBgPanel), TextColor(TokenFg), ShadowLg(), TextSm(),
			TransitionAll(), Duration(200),
			Starting(Opacity(Number(0))),
			StateClosed(Opacity(Number(0))),
		),
		PartStyle(partIndicator,
			InlineFlex(), FlexNone(), W(5), H(5), TextColor(TokenFgInfo),
			DirectChildren(Flex(), WFull(), HFull()),
			AllDescendants(WFull(), HFull()),
			In(SelectorParam(".gomix-toast[data-type=success]"), TextColor(TokenFgSuccess)),
			In(SelectorParam(".gomix-toast[data-type=warning]"), TextColor(TokenFgWarning)),
			In(SelectorParam(".gomix-toast[data-type=error]"), TextColor(TokenFgError)),
			In(SelectorParam(".gomix-toast[data-type=loading]"), TextColor(TokenFgMuted)),
		),
		PartStyle(partContent, Flex(), FlexCol(), Gap(1), FlexBy(Number(1)), MinW(0)),
		PartStyle(partTitle, FontSemibold()),
		PartStyle(partDescription, TextColor(TokenFgMuted)),
	),

	RecipeVariant(keyPlacement, string(PlacementTopStart), PartStyle(partGroup, CssTop(0), Start(0), FlexColReverse())),
	RecipeVariant(keyPlacement, string(PlacementTop), PartStyle(partGroup, CssTop(0), InsetX(0), MxAuto(), FlexColReverse())),
	RecipeVariant(keyPlacement, string(PlacementTopEnd), PartStyle(partGroup, CssTop(0), End(0), FlexColReverse())),
	RecipeVariant(keyPlacement, string(PlacementBottomStart), PartStyle(partGroup, CssBottom(0), Start(0))),
	RecipeVariant(keyPlacement, string(PlacementBottom), PartStyle(partGroup, CssBottom(0), InsetX(0), MxAuto())),
	RecipeVariant(keyPlacement, string(PlacementBottomEnd), PartStyle(partGroup, CssBottom(0), End(0))),

	RecipeStylesheet(stylesheet),
)
