package alpinejs

import (
	"testing"

	"github.com/raitucarp/gomix/element"
)

func TestAnchorPositions(t *testing.T) {
	cases := map[string]func(*xAnchor) *xAnchor{
		"x-anchor.bottom":       (*xAnchor).Bottom,
		"x-anchor.bottom-start": (*xAnchor).BottomStart,
		"x-anchor.bottom-end":   (*xAnchor).BottomEnd,
		"x-anchor.top":          (*xAnchor).Top,
		"x-anchor.top-start":    (*xAnchor).TopStart,
		"x-anchor.top-end":      (*xAnchor).TopEnd,
		"x-anchor.left":         (*xAnchor).Left,
		"x-anchor.left-start":   (*xAnchor).LeftStart,
		"x-anchor.left-end":     (*xAnchor).LeftEnd,
		"x-anchor.right":        (*xAnchor).Right,
		"x-anchor.right-start":  (*xAnchor).RightStart,
		"x-anchor.right-end":    (*xAnchor).RightEnd,
	}
	for attribute, position := range cases {
		menu := element.Div().Element()
		position(Alpine(menu).Anchor("button")).Attribute()
		if got := menu.GetAttribute(attribute); got != "$refs.button" {
			t.Errorf("%s = %q, want $refs.button", attribute, got)
		}
	}
}
