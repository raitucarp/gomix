package text

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/styles"
)

// RootComponent is a run of text.
type RootComponent struct {
	element *element.HtmlElement
}

// Root renders a paragraph holding children: text nodes and inline
// components such as Em, Code or Link.
func Root(children ...components.IsComponent) *RootComponent {
	element := element.P().Element()
	recipe.Part(element, ui.RootPart)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &RootComponent{element: element}
}

// As renders the text as another element, such as Span inside a sentence.
func (text *RootComponent) As(tag Tag) *RootComponent {
	text.element.ChangeTagName(string(tag))
	return text
}

// Size sets the text's size.
func (text *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(text.element, ui.KeySize, string(size))
	return text
}

// Weight sets the thickness of the text's letters.
func (text *RootComponent) Weight(weight Weight) *RootComponent {
	recipe.Set(text.element, keyWeight, string(weight))
	return text
}

// Tone colours the text by what it says.
func (text *RootComponent) Tone(tone Tone) *RootComponent {
	recipe.Set(text.element, keyTone, string(tone))
	return text
}

// Truncate keeps the text on one line, ending it with an ellipsis where it
// overflows.
func (text *RootComponent) Truncate() *RootComponent {
	text.element.AddAttributeBool("data-truncate")
	return text
}

// LineClamp shows at most lines lines of the text, ending the last with an
// ellipsis.
func (text *RootComponent) LineClamp(lines int) *RootComponent {
	text.element.Style(styles.LineClamp(lines))
	return text
}

// Element returns the text's element.
func (text *RootComponent) Element() *element.HtmlElement { return text.element }

// Component returns the text for utility styles.
func (text *RootComponent) Component() *components.Comp { return &components.Comp{El: text.element} }
