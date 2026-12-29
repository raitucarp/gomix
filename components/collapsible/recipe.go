package collapsible

// recipe is the collapsible's default look. Apps can extend it.
//
// The section's box is the details element's details-content
// pseudo-element. With interpolate-size it can transition between no
// height and its natural height; content-visibility is switched discretely
// at the end of closing, so the section stays visible while it slides shut.
var recipe = NewRecipe("collapsible",
	RecipeBase(
		RootStyle(
			CSSProperty("interpolate-size", "allow-keywords"),
			DetailsContent(
				HValueBy(Number(0)), OverflowYClip(),
				Transition(Literal("height, content-visibility")), TransitionDiscrete(), Duration(200), Ease(Literal("ease-out")),
			),
			Open(DetailsContent(HAuto())),
			MotionReduce(DetailsContent(TransitionNone())),
		),
		PartStyle(partTrigger,
			Flex(), ItemsCenter(), Gap(2), ListNone(), CursorPointer(), SelectNone(),
			FontMedium(), TextColor(TokenFg), RoundedSm(),
			FocusVisible(OutlineColor(TokenPaletteFocusRing)),
			Aria(SelectorParam("disabled=true"), PointerEventsNone(), Opacity(Number(0.5))),
		),
		PartStyle(partIndicator,
			FlexNone(), TransitionTransform(), TextColor(TokenFgMuted),
			In(SelectorParam("details[open] > summary"), Rotate(180)),
			MotionReduce(TransitionNone()),
		),
		PartStyle(partContent, Pt(2)),
	),
)
