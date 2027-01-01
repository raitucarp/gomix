package statistic

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/glyph"
	"github.com/raitucarp/gomix/components/internal/messages"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/i18n"
	"github.com/raitucarp/gomix/styles"
)

// IndicatorComponent marks which way a value moved.
type IndicatorComponent struct {
	element *element.HtmlElement
	text    *element.HtmlElement
}

// UpIndicator marks a rise, with a green upward arrow and the words
// "Increased by" for assistive technology. Follow it with the amount.
func UpIndicator(children ...components.IsComponent) *IndicatorComponent {
	return indicator(glyph.TrendUp, ui.PaletteGreen, messages.Messages.IncreasedBy(), children)
}

// DownIndicator marks a fall, with a red downward arrow and the words
// "Decreased by" for assistive technology. Follow it with the amount.
func DownIndicator(children ...components.IsComponent) *IndicatorComponent {
	return indicator(glyph.TrendDown, ui.PaletteRed, messages.Messages.DecreasedBy(), children)
}

// indicator renders an arrow glyph in palette, with text read in its
// place, followed by children.
func indicator(arrow ui.GlyphName, palette ui.Palette, text i18n.Phrase, children []components.IsComponent) *IndicatorComponent {
	theElement := element.Span().Element()
	recipe.Part(theElement, partIndicator)
	theElement.AddAttribute("data-trend", string(arrow))
	ui.SetPalette(theElement, palette)
	hidden := element.Span(element.Translation(text), element.Text(" ")).Element().Style(styles.SrOnly())
	theElement.Children(glyph.Render(arrow), hidden)
	for _, child := range children {
		theElement.Children(child.Element())
	}
	return &IndicatorComponent{element: theElement, text: hidden}
}

// Palette sets the indicator's colour, such as red for a rise in costs.
func (indicator *IndicatorComponent) Palette(palette ui.Palette) *IndicatorComponent {
	ui.SetPalette(indicator.element, palette)
	return indicator
}

// Label replaces the words read in place of the arrow, such as "Costs rose
// by".
func (indicator *IndicatorComponent) Label(text string) *IndicatorComponent {
	node := indicator.text.GetNode()
	for node.FirstChild != nil {
		node.RemoveChild(node.FirstChild)
	}
	indicator.text.Children(element.Text(text + " "))
	return indicator
}

// Element returns the indicator's element.
func (indicator *IndicatorComponent) Element() *element.HtmlElement { return indicator.element }
