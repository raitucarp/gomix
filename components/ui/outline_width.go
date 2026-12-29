package ui

import (
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// OutlineWidth sets an element's outline width in pixels, as styles.Outline
// does. Components use it for focus rings: a component with its own Outline
// variant declares the name Outline, which then hides styles.Outline from
// its generated aliases.
func OutlineWidth(pixels float64) styles.ApplyProp {
	return styles.Outline(value.Px(pixels))
}
