package statistic

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// RootComponent is a statistic.
type RootComponent struct {
	element *element.HtmlElement
}

// Root renders a statistic holding its Label, its value (Value or ValueText)
// and any HelpText.
func Root(children ...components.IsComponent) *RootComponent {
	statistic := &RootComponent{element: element.Dl().Element()}
	recipe.Part(statistic.element, ui.RootPart)
	for _, child := range children {
		statistic.element.Children(child.Element())
	}
	return statistic
}

// Size sets the statistic's size.
func (statistic *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(statistic.element, ui.KeySize, string(size))
	return statistic
}

// Element returns the statistic's element.
func (statistic *RootComponent) Element() *element.HtmlElement { return statistic.element }

// Component returns the statistic for utility styles.
func (statistic *RootComponent) Component() *components.Comp {
	return &components.Comp{El: statistic.element}
}
