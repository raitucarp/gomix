package native_select

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/glyph"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"golang.org/x/net/html"
)

// RootComponent is a native select with its indicator.
type RootComponent struct {
	element *element.HtmlElement
	field   *element.HtmlElement
}

// Root renders a select of the given options and option groups.
func Root(options ...components.IsComponent) *RootComponent {
	theElement := element.Div().Element()
	recipe.Part(theElement, ui.RootPart)
	field := element.Select().Element()
	recipe.Part(field, partField)
	for _, option := range options {
		field.Children(option.Element())
	}
	indicator := glyph.Render(ui.GlyphChevronDown)
	recipe.Part(indicator, partIndicator)
	theElement.Children(field, indicator)
	return &RootComponent{element: theElement, field: field}
}

// Name sets the name the chosen value is submitted under.
func (selection *RootComponent) Name(name string) *RootComponent {
	selection.field.AddAttribute("name", name)
	return selection
}

// Placeholder adds a first, empty choice showing text, selected until the
// user picks another. With Required, the form refuses to submit it.
func (selection *RootComponent) Placeholder(text string) *RootComponent {
	placeholder := element.Div(element.Text(text)).Element()
	placeholder.ChangeTagName("option")
	placeholder.AddAttribute("value", "")
	placeholder.AddAttributeBool("disabled")
	placeholder.AddAttributeBool("selected")
	node := selection.field.GetNode()
	node.InsertBefore(placeholder.GetNode(), node.FirstChild)
	selection.field.AddAttributeBool("data-placeholder")
	return selection
}

// DefaultValue selects the option with value when the page loads.
func (selection *RootComponent) DefaultValue(value string) *RootComponent {
	for node := range selection.field.GetNode().Descendants() {
		if node.Type != html.ElementNode || node.Data != "option" {
			continue
		}
		selected := false
		for _, attribute := range node.Attr {
			if attribute.Key == "value" && attribute.Val == value {
				selected = true
			}
		}
		setSelected(node, selected)
	}
	return selection
}

// setSelected adds or removes an option's selected attribute.
func setSelected(option *html.Node, selected bool) {
	kept := option.Attr[:0]
	for _, attribute := range option.Attr {
		if attribute.Key != "selected" {
			kept = append(kept, attribute)
		}
	}
	option.Attr = kept
	if selected {
		option.Attr = append(option.Attr, html.Attribute{Key: "selected"})
	}
}

// Id sets the id of the select element.
func (selection *RootComponent) Id(identifier element.ElementIdentifier) *RootComponent {
	selection.field.AddAttribute("id", string(identifier))
	return selection
}

// Required makes the form refuse to submit while the empty placeholder is
// chosen.
func (selection *RootComponent) Required() *RootComponent {
	selection.field.AddAttributeBool("required")
	return selection
}

// Disabled disables the select: it is dimmed, cannot be focused and is not
// submitted.
func (selection *RootComponent) Disabled() *RootComponent {
	selection.field.AddAttributeBool("disabled")
	selection.element.AddAttributeBool("data-disabled")
	return selection
}

// Invalid marks the choice as wrong: the border turns red and assistive
// technology announces it.
func (selection *RootComponent) Invalid() *RootComponent {
	selection.field.Aria("invalid", "true")
	selection.field.AddAttributeBool("data-invalid")
	return selection
}

// Variant sets the select's look.
func (selection *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(selection.element, ui.KeyVariant, string(variant))
	return selection
}

// Size sets the select's height, padding and text size.
func (selection *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(selection.element, ui.KeySize, string(size))
	return selection
}

// Palette sets the colour of the focus ring.
func (selection *RootComponent) Palette(palette ui.Palette) *RootComponent {
	ui.SetPalette(selection.element, palette)
	return selection
}

// Element returns the select's wrapper element.
func (selection *RootComponent) Element() *element.HtmlElement { return selection.element }

// Component returns the select for utility styles.
func (selection *RootComponent) Component() *components.Comp {
	return &components.Comp{El: selection.element}
}
