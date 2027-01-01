package wrap

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/styles"
)

// RootComponent is a wrap.
type RootComponent struct {
	element *element.HtmlElement
}

// Root renders children in rows that wrap, with even gaps between them.
func Root(children ...components.IsComponent) *RootComponent {
	wrap := &RootComponent{element: element.Div().Element()}
	recipe.Part(wrap.element, ui.RootPart)
	for _, child := range children {
		wrap.element.Children(child.Element())
	}
	return wrap
}

// Align places children within their line.
func (wrap *RootComponent) Align(align Align) *RootComponent {
	recipe.Set(wrap.element, keyAlign, string(align))
	return wrap
}

// Justify places each line's children along it.
func (wrap *RootComponent) Justify(justify Justify) *RootComponent {
	recipe.Set(wrap.element, keyJustify, string(justify))
	return wrap
}

// Gap sets the space between children and between lines, in spacing
// units.
func (wrap *RootComponent) Gap(units int) *RootComponent {
	wrap.element.Style(styles.Gap(units))
	return wrap
}

// ColumnGap sets the space between children on a line, in spacing units.
func (wrap *RootComponent) ColumnGap(units int) *RootComponent {
	wrap.element.Style(styles.GapX(units))
	return wrap
}

// RowGap sets the space between lines, in spacing units.
func (wrap *RootComponent) RowGap(units int) *RootComponent {
	wrap.element.Style(styles.GapY(units))
	return wrap
}

// Element returns the wrap's element.
func (wrap *RootComponent) Element() *element.HtmlElement { return wrap.element }

// Component returns the wrap for utility styles.
func (wrap *RootComponent) Component() *components.Comp { return &components.Comp{El: wrap.element} }
