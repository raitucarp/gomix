package toolbar

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// RootComponent is a toolbar.
type RootComponent struct {
	element     *element.HtmlElement
	separators  []*element.HtmlElement
	orientation behavior.Orientation
}

// Root renders a horizontal toolbar of controls.
func Root(children ...components.IsComponent) *RootComponent {
	toolbar := &RootComponent{element: element.Div().Element(), orientation: ui.OrientationHorizontal}
	recipe.Part(toolbar.element, ui.RootPart)
	toolbar.element.Role("toolbar")
	for _, child := range children {
		toolbar.element.Children(child.Element())
		toolbar.separators = append(toolbar.separators, separatorsIn(child)...)
	}
	toolbar.focusGroup()
	toolbar.orientSeparators()
	return toolbar
}

// separatorsIn returns the separators a child is or holds.
func separatorsIn(child components.IsComponent) []*element.HtmlElement {
	switch part := child.(type) {
	case *SeparatorComponent:
		return []*element.HtmlElement{part.element}
	case *GroupComponent:
		return part.separators
	}
	return nil
}

// focusGroup makes the toolbar one Tab stop whose arrow keys follow its
// orientation, stopping at the ends as Open UI's toolbar does.
func (toolbar *RootComponent) focusGroup() {
	behavior.RovingFocus(toolbar.element, behavior.RovingOptions{Orientation: toolbar.orientation, NoLoop: true, NoTypeahead: true})
}

// orientSeparators makes each separator run across the toolbar.
func (toolbar *RootComponent) orientSeparators() {
	across := ui.OrientationVertical
	if toolbar.orientation == ui.OrientationVertical {
		across = ui.OrientationHorizontal
	}
	for _, separator := range toolbar.separators {
		separator.Aria("orientation", string(across))
	}
}

// Label names the toolbar for assistive technology, as in "Formatting".
func (toolbar *RootComponent) Label(label string) *RootComponent {
	toolbar.element.Aria("label", label)
	return toolbar
}

// Orientation lays the controls out in a row (the default) or a column;
// the arrow keys follow.
func (toolbar *RootComponent) Orientation(orientation behavior.Orientation) *RootComponent {
	toolbar.orientation = orientation
	recipe.Set(toolbar.element, ui.KeyOrientation, string(orientation))
	toolbar.element.Aria("orientation", string(orientation))
	toolbar.focusGroup()
	toolbar.orientSeparators()
	return toolbar
}

// Variant sets the toolbar's look.
func (toolbar *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(toolbar.element, ui.KeyVariant, string(variant))
	return toolbar
}

// Size sets the height of the toolbar's controls.
func (toolbar *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(toolbar.element, ui.KeySize, string(size))
	return toolbar
}

// Palette sets the colours of the focus ring and pressed controls.
func (toolbar *RootComponent) Palette(palette ui.Palette) *RootComponent {
	ui.SetPalette(toolbar.element, palette)
	return toolbar
}

// Element returns the toolbar's element.
func (toolbar *RootComponent) Element() *element.HtmlElement { return toolbar.element }

// Component returns the toolbar for utility styles.
func (toolbar *RootComponent) Component() *components.Comp {
	return &components.Comp{El: toolbar.element}
}
