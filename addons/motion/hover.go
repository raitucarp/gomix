package motion

// Hover is how an element responds to the pointer resting on it.
type Hover string

const (
	HoverLift  Hover = "lift"
	HoverGrow  Hover = "grow"
	HoverGlow  Hover = "glow"
	HoverTilt  Hover = "tilt"
	HoverShine Hover = "shine"
)

// Hover plays an effect while the pointer rests on the element or it has
// keyboard focus.
func (effects *Effects) Hover(hover Hover) *Effects {
	return effects.set(hoverAttribute, string(hover))
}
