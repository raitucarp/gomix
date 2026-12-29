package clipboard

import (
	"strconv"
	"time"
)

// defaultCopiedMessage is announced after a copy unless CopiedMessage
// sets another.
const defaultCopiedMessage = "Copied"

// RootComponent is a clipboard: a value and the parts that show and copy
// it.
type RootComponent struct {
	element *HtmlElement
	status  *HtmlElement
}

// Root renders a clipboard holding value, with its parts as children,
// such as a Label, an Input or ValueText, and a Trigger.
func Root(value string, children ...IsComponent) *RootComponent {
	element := Div().Element()
	recipe.Part(element, RootPart)
	element.AddAttribute("data-value", value)
	for _, child := range children {
		element.Children(withValue(child, value))
	}

	status := Span().Element()
	recipe.Part(status, partStatus)
	status.Role("status")
	status.AddAttribute("data-message", defaultCopiedMessage)
	element.Children(status)
	return &RootComponent{element: element, status: status}
}

// withValue returns child's element, with the clipboard's value filled in
// if child shows it.
func withValue(child IsComponent, value string) *HtmlElement {
	switch part := child.(type) {
	case *InputComponent:
		part.element.AddAttribute("value", value)
	case *ValueTextComponent:
		part.element.Children(Text(value))
	case *ControlComponent:
		for _, grandchild := range part.children {
			part.element.Children(withValue(grandchild, value))
		}
		part.children = nil
	}
	return child.Element()
}

// Timeout sets how long the clipboard stays marked as copied, two seconds
// unless set.
func (clipboard *RootComponent) Timeout(timeout time.Duration) *RootComponent {
	clipboard.element.AddAttribute("data-timeout", strconv.FormatInt(timeout.Milliseconds(), 10))
	return clipboard
}

// CopiedMessage sets what screen readers announce after a copy, "Copied"
// unless set.
func (clipboard *RootComponent) CopiedMessage(text string) *RootComponent {
	clipboard.status.AddAttribute("data-message", text)
	return clipboard
}

// Size sets the size of the trigger and input.
func (clipboard *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(clipboard.element, KeySize, string(size))
	return clipboard
}

// Palette sets the colours of the focus ring and the copied state.
func (clipboard *RootComponent) Palette(palette Palette) *RootComponent {
	SetPalette(clipboard.element, palette)
	return clipboard
}

// Element returns the clipboard's element.
func (clipboard *RootComponent) Element() *HtmlElement { return clipboard.element }

// Component returns the clipboard for utility styles.
func (clipboard *RootComponent) Component() *Comp { return &Comp{El: clipboard.element} }
