package presence

// slideDistance is how far, in spacing steps, a slide travels.
const slideDistance = 4

// slide moves the content by relative positioning, from away to here.
// Offsets rather than translate keep the start and end sides logical, so
// slides follow the text direction.
func slide(away ApplyProp, here ApplyProp) []PartProps {
	return []PartProps{RootStyle(Relative()), PartStyle(partAway, away), PartStyle(partHere, here)}
}

// recipe draws the transition stages of each animation and speed. Apps
// can extend it.
var recipe = NewRecipe("presence",
	RecipeBase(
		PartStyle(partEnter, TransitionAll(), EaseOut(), MotionReduce(TransitionNone())),
		PartStyle(partLeave, TransitionAll(), EaseIn(), MotionReduce(TransitionNone())),
		PartStyle(partAway, Opacity(Number(0))),
		PartStyle(partHere, Opacity(Number(1))),
	),

	RecipeVariant(keyAnimation, string(AnimationFade)),
	RecipeVariant(keyAnimation, string(AnimationScale), PartStyle(partAway, Scale(95))),
	RecipeVariant(keyAnimation, string(AnimationSlideFromTop), slide(CssTop(-slideDistance), CssTop(0))...),
	RecipeVariant(keyAnimation, string(AnimationSlideFromBottom), slide(CssTop(slideDistance), CssTop(0))...),
	RecipeVariant(keyAnimation, string(AnimationSlideFromStart), slide(Start(-slideDistance), Start(0))...),
	RecipeVariant(keyAnimation, string(AnimationSlideFromEnd), slide(Start(slideDistance), Start(0))...),

	RecipeVariant(keySpeed, string(SpeedFast), PartStyle(partEnter, Duration(100)), PartStyle(partLeave, Duration(75))),
	RecipeVariant(keySpeed, string(SpeedNormal), PartStyle(partEnter, Duration(200)), PartStyle(partLeave, Duration(150))),
	RecipeVariant(keySpeed, string(SpeedSlow), PartStyle(partEnter, Duration(400)), PartStyle(partLeave, Duration(300))),

	RecipeDefault(keyAnimation, string(AnimationFade)),
	RecipeDefault(keySpeed, string(SpeedNormal)),
)
