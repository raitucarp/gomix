package carousel

// recipe is the carousel's default look. Apps can extend it.
//
// Each slide is as wide as the container, less the gaps, shared between
// the slides of a page.
var recipe = NewRecipe("carousel",
	RecipeBase(
		RootStyle(
			CSSProperty("--"+slidesPerPageName, "1"),
			CSSProperty("--"+spacingName, spacing(4)),
			Flex(), FlexCol(), Gap(3), WFull(), MinW(0),
		),
		PartStyle(partItemGroup,
			Relative(), Flex(), GapBy(spacingValue), OverflowXAuto(), SnapX(), SnapMandatory(), ScrollSmooth(),
			CSSProperty("scrollbar-width", "none"), RoundedLg(), OverscrollXContain(),
			FocusVisible(OutlineColor(TokenPaletteFocusRing)),
			MotionReduce(ScrollAuto()),
		),
		PartStyle(partItem, FlexNone(), SnapStart(), SnapAlways(), MinW(0), WBy(slideWidth)),
		PartStyle(partControl, Flex(), ItemsCenter(), JustifyCenter(), Gap(2)),
		PartStyle(partIndicatorGroup, Flex(), ItemsCenter(), Gap(2), Is(SelectorParam("[hidden]"), Hidden())),
		PartStyle(partIndicator,
			Size(2), RoundedFull(), Border(Number(0)), Ps(0), Pe(0), CursorPointer(), BgColor(TokenBorderEmphasized),
			TransitionAll(), Duration(200),
			Hover(BgColor(TokenFgSubtle)),
			FocusVisible(OutlineColor(TokenPaletteFocusRing)),
			StateCurrent(BgColor(TokenPaletteSolid), WBy(Rem(1.5))),
			MotionReduce(TransitionNone()),
		),
		PartStyle(partPrevTrigger, triggerStyle...),
		PartStyle(partNextTrigger, triggerStyle...),
		PartStyle(partAutoplayTrigger, triggerStyle...),
		PartStyle(partAutoplayGlyph, Is(SelectorParam("[hidden]"), Hidden())),
	),

	RecipeVariant(KeyOrientation, string(OrientationVertical),
		PartStyle(partItemGroup, FlexCol(), OverflowXHidden(), OverflowYAuto(), SnapY(), FlexBy(Number(1)), MinH(0)),
		PartStyle(partItem, WFull(), HValueBy(slideWidth)),
	),

	RecipeDefault(KeyOrientation, string(OrientationHorizontal)),
)

// triggerStyle is the look of the round previous, next and pause buttons.
var triggerStyle = []ApplyProp{
	InlineFlex(), ItemsCenter(), JustifyCenter(), Size(8), RoundedFull(), FlexNone(),
	TextColor(TokenFg), BgColor(TokenBg), Border(), BorderColor(TokenBorder), CursorPointer(),
	TransitionColors(), Duration(150),
	Hover(BgColor(TokenBgSubtle)),
	FocusVisible(OutlineColor(TokenPaletteFocusRing)),
	StateDisabled(Opacity(Number(0.4)), CursorNotAllowed()),
}

var (
	// spacingValue is the space between slides.
	spacingValue = Property(spacingName)
	// slideWidth is a slide's share of the container:
	// (100% - (slides - 1) × spacing) / slides.
	slideWidth = Calc(Fraction(
		Calc(Subtract(Percent(100), Mul(Calc(Subtract(Property(slidesPerPageName), Number(1))), spacingValue))),
		Property(slidesPerPageName),
	))
)

// spacing is steps of the theme's spacing scale, as a CSS value.
func spacing(steps int) string {
	return Calc(Mul(Property("spacing"), Number(steps))).Value()
}
