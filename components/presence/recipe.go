package presence

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// slideDistance is how far, in spacing steps, a slide travels.
const slideDistance = 4

// slide moves the content by relative positioning, from away to here.
// Offsets rather than translate keep the start and end sides logical, so
// slides follow the text direction.
func slide(away styles.ApplyProp, here styles.ApplyProp) []ui.PartProps {
	return []ui.PartProps{ui.RootStyle(styles.Relative()), ui.PartStyle(partAway, away), ui.PartStyle(partHere, here)}
}

// recipe draws the transition stages of each animation and speed. Apps
// can extend it.
var recipe = ui.NewRecipe("presence",
	ui.RecipeBase(
		ui.PartStyle(partEnter, styles.TransitionAll(), styles.EaseOut(), styles.MotionReduce(styles.TransitionNone())),
		ui.PartStyle(partLeave, styles.TransitionAll(), styles.EaseIn(), styles.MotionReduce(styles.TransitionNone())),
		ui.PartStyle(partAway, styles.Opacity(value.Number(0))),
		ui.PartStyle(partHere, styles.Opacity(value.Number(1))),
	),

	ui.RecipeVariant(keyAnimation, string(AnimationFade)),
	ui.RecipeVariant(keyAnimation, string(AnimationScale), ui.PartStyle(partAway, styles.Scale(95))),
	ui.RecipeVariant(keyAnimation, string(AnimationSlideFromTop), slide(styles.Top(-slideDistance), styles.Top(0))...),
	ui.RecipeVariant(keyAnimation, string(AnimationSlideFromBottom), slide(styles.Top(slideDistance), styles.Top(0))...),
	ui.RecipeVariant(keyAnimation, string(AnimationSlideFromStart), slide(styles.Start(-slideDistance), styles.Start(0))...),
	ui.RecipeVariant(keyAnimation, string(AnimationSlideFromEnd), slide(styles.Start(slideDistance), styles.Start(0))...),

	ui.RecipeVariant(keySpeed, string(SpeedFast), ui.PartStyle(partEnter, styles.Duration(100)), ui.PartStyle(partLeave, styles.Duration(75))),
	ui.RecipeVariant(keySpeed, string(SpeedNormal), ui.PartStyle(partEnter, styles.Duration(200)), ui.PartStyle(partLeave, styles.Duration(150))),
	ui.RecipeVariant(keySpeed, string(SpeedSlow), ui.PartStyle(partEnter, styles.Duration(400)), ui.PartStyle(partLeave, styles.Duration(300))),

	ui.RecipeDefault(keyAnimation, string(AnimationFade)),
	ui.RecipeDefault(keySpeed, string(SpeedNormal)),
)
