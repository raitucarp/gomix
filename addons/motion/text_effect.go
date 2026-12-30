package motion

// TextEffect paints text with the blend's hues.
type TextEffect string

const (
	// TextGradient paints text with a still gradient.
	TextGradient TextEffect = "gradient"
	// TextShimmer paints text with a gradient that flows along it.
	TextShimmer TextEffect = "shimmer"
)

// Text paints the element's text with the blend's hues.
func (effects *Effects) Text(effect TextEffect) *Effects {
	return effects.set(textAttribute, string(effect))
}
