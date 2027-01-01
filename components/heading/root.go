package heading

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/styles"
)

// RootComponent is a heading.
type RootComponent struct {
	element *element.HtmlElement
}

// Root renders a level 2 heading holding children.
func Root(children ...components.IsComponent) *RootComponent {
	element := element.H2().Element()
	recipe.Part(element, ui.RootPart)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &RootComponent{element: element}
}

// As sets the heading's level in the document outline. The size stays as
// it is, so a level 1 heading can be drawn small and a level 3 one large.
func (heading *RootComponent) As(level Level) *RootComponent {
	heading.element.ChangeTagName(string(level))
	return heading
}

// Size sets the heading's size.
func (heading *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(heading.element, ui.KeySize, string(size))
	return heading
}

// Weight sets the thickness of the heading's letters.
func (heading *RootComponent) Weight(weight Weight) *RootComponent {
	recipe.Set(heading.element, keyWeight, string(weight))
	return heading
}

// Truncate keeps the heading on one line, ending it with an ellipsis
// where it overflows.
func (heading *RootComponent) Truncate() *RootComponent {
	heading.element.AddAttributeBool("data-truncate")
	return heading
}

// LineClamp shows at most lines lines of the heading, ending the last with
// an ellipsis.
func (heading *RootComponent) LineClamp(lines int) *RootComponent {
	heading.element.Style(styles.LineClamp(lines))
	return heading
}

// Element returns the heading's element.
func (heading *RootComponent) Element() *element.HtmlElement { return heading.element }

// Component returns the heading for utility styles.
func (heading *RootComponent) Component() *components.Comp {
	return &components.Comp{El: heading.element}
}
