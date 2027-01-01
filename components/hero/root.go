package hero

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// RootComponent is a hero.
type RootComponent struct {
	element *element.HtmlElement
}

// Root renders a hero of parts: an Eyebrow, a Title, a Description,
// Actions and Media, or any other content. Media goes beside or under the
// rest, wherever it is given; the other parts keep their order.
func Root(parts ...components.IsComponent) *RootComponent {
	theElement := element.Section().Element()
	recipe.Part(theElement, ui.RootPart)
	content := element.Div().Element()
	recipe.Part(content, partContent)
	theElement.Children(content)
	for _, part := range parts {
		if media, isMedia := part.(*MediaComponent); isMedia {
			theElement.Children(media.element)
			continue
		}
		content.Children(part.Element())
	}
	return &RootComponent{element: theElement}
}

// Layout sets how the text and the media are arranged.
func (hero *RootComponent) Layout(layout Layout) *RootComponent {
	recipe.Set(hero.element, KeyLayout, string(layout))
	return hero
}

// Size sets the hero's size: its spacing and the size of its title.
func (hero *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(hero.element, ui.KeySize, string(size))
	return hero
}

// Palette sets the colours of the eyebrow, and of anything inside that
// follows the palette.
func (hero *RootComponent) Palette(palette ui.Palette) *RootComponent {
	ui.SetPalette(hero.element, palette)
	return hero
}

// Element returns the hero's element.
func (hero *RootComponent) Element() *element.HtmlElement { return hero.element }

// Component returns the hero for utility styles.
func (hero *RootComponent) Component() *components.Comp { return &components.Comp{El: hero.element} }
