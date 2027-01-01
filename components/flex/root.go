package flex

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/styles"
)

// RootComponent is a flex container.
type RootComponent struct {
	element *element.HtmlElement
}

// Root renders a flex row of children.
func Root(children ...components.IsComponent) *RootComponent {
	flex := &RootComponent{element: element.Div().Element()}
	recipe.Part(flex.element, ui.RootPart)
	for _, child := range children {
		flex.element.Children(child.Element())
	}
	return flex
}

// Direction sets the axis the children are laid out along.
func (flex *RootComponent) Direction(direction Direction) *RootComponent {
	recipe.Set(flex.element, keyDirection, string(direction))
	return flex
}

// Align places the children across the axis.
func (flex *RootComponent) Align(align Align) *RootComponent {
	recipe.Set(flex.element, keyAlign, string(align))
	return flex
}

// Justify places the children along the axis.
func (flex *RootComponent) Justify(justify Justify) *RootComponent {
	recipe.Set(flex.element, keyJustify, string(justify))
	return flex
}

// Wrap lets children flow onto more lines when they do not fit on one.
func (flex *RootComponent) Wrap() *RootComponent {
	recipe.Set(flex.element, keyWrap, "wrap")
	return flex
}

// WrapReverse wraps children onto more lines, stacking the lines in
// reverse.
func (flex *RootComponent) WrapReverse() *RootComponent {
	recipe.Set(flex.element, keyWrap, "wrap-reverse")
	return flex
}

// Inline makes the flex flow inside a line of text, as wide as its
// children. It renders a span, which a paragraph may hold, so give it
// text and other inline children only.
func (flex *RootComponent) Inline() *RootComponent {
	flex.element.ChangeTagName("span")
	recipe.Set(flex.element, keyInline, "true")
	return flex
}

// Gap sets the space between children, in spacing units.
func (flex *RootComponent) Gap(units int) *RootComponent {
	flex.element.Style(styles.Gap(units))
	return flex
}

// ColumnGap sets the space between children side by side, in spacing
// units.
func (flex *RootComponent) ColumnGap(units int) *RootComponent {
	flex.element.Style(styles.GapX(units))
	return flex
}

// RowGap sets the space between wrapped lines, in spacing units.
func (flex *RootComponent) RowGap(units int) *RootComponent {
	flex.element.Style(styles.GapY(units))
	return flex
}

// Element returns the flex's element.
func (flex *RootComponent) Element() *element.HtmlElement { return flex.element }

// Component returns the flex for utility styles.
func (flex *RootComponent) Component() *components.Comp { return &components.Comp{El: flex.element} }
