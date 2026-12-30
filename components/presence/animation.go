package presence

// Animation is how content enters and leaves.
type Animation string

const (
	// AnimationFade fades the content in and out.
	AnimationFade Animation = "fade"
	// AnimationScale fades the content while it grows from, and shrinks to, a
	// slightly smaller size.
	AnimationScale Animation = "scale"
	// AnimationSlideFromTop fades the content while it slides down into place.
	AnimationSlideFromTop Animation = "slide-from-top"
	// AnimationSlideFromBottom fades the content while it slides up into place.
	AnimationSlideFromBottom Animation = "slide-from-bottom"
	// AnimationSlideFromStart fades the content while it slides in from the start
	// side: the left in left-to-right text.
	AnimationSlideFromStart Animation = "slide-from-start"
	// AnimationSlideFromEnd fades the content while it slides in from the end side.
	AnimationSlideFromEnd Animation = "slide-from-end"
)

// Speed is how long the animation takes.
type Speed string

const (
	// SpeedFast takes 100 milliseconds to enter, 75 to leave.
	SpeedFast Speed = "fast"
	// SpeedNormal takes 200 milliseconds to enter, 150 to leave.
	SpeedNormal Speed = "normal"
	// SpeedSlow takes 400 milliseconds to enter, 300 to leave.
	SpeedSlow Speed = "slow"
)
