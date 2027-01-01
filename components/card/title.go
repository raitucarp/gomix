package card

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
	"strconv"
)

// TitleComponent is a card's heading.
type TitleComponent struct {
	element *element.HtmlElement
}

// Title renders a card's heading, an h3 unless Level says otherwise.
func Title(children ...components.IsComponent) *TitleComponent {
	element := element.H3().Element()
	recipe.Part(element, partTitle)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &TitleComponent{element: element}
}

// Level makes the title a heading of level 1 to 6, to fit the page's
// outline. Other levels are ignored.
func (title *TitleComponent) Level(level int) *TitleComponent {
	if level >= 1 && level <= 6 {
		title.element.ChangeTagName("h" + strconv.Itoa(level))
	}
	return title
}

// Element returns the title's element.
func (title *TitleComponent) Element() *element.HtmlElement { return title.element }
