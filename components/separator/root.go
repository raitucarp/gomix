package separator

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// RootComponent is a separator.
type RootComponent struct {
	element     *element.HtmlElement
	orientation behavior.Orientation
	labelled    bool
}

// Root renders a horizontal separator line.
func Root() *RootComponent {
	separator := &RootComponent{element: element.Hr().Element(), orientation: ui.OrientationHorizontal}
	recipe.Part(separator.element, ui.RootPart)
	return separator
}

// Variant sets the line style.
func (separator *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(separator.element, ui.KeyVariant, string(variant))
	return separator
}

// Size sets the thickness of the line.
func (separator *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(separator.element, ui.KeySize, string(size))
	return separator
}

// Orientation sets the direction of the line. A vertical separator
// stretches to the height of the row it sits in.
func (separator *RootComponent) Orientation(orientation behavior.Orientation) *RootComponent {
	separator.orientation = orientation
	recipe.Set(separator.element, ui.KeyOrientation, string(orientation))
	separator.describeOrientation()
	return separator
}

// describeOrientation tells assistive technology that a plain separator
// is vertical; hr is horizontal unless told otherwise.
func (separator *RootComponent) describeOrientation() {
	if separator.orientation == ui.OrientationVertical && !separator.labelled {
		separator.element.Aria("orientation", "vertical")
	} else {
		separator.element.RemoveAttribute("aria-orientation")
	}
}

// Element returns the separator's element.
func (separator *RootComponent) Element() *element.HtmlElement { return separator.element }

// Component returns the separator for utility styles.
func (separator *RootComponent) Component() *components.Comp {
	return &components.Comp{El: separator.element}
}
