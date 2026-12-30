package native_select

import "golang.org/x/net/html"

// RootComponent is a native select with its indicator.
type RootComponent struct {
	element *HtmlElement
	field   *HtmlElement
}

// Root renders a select of the given options and option groups.
func Root(options ...IsComponent) *RootComponent {
	element := Div().Element()
	recipe.Part(element, RootPart)
	field := Select().Element()
	recipe.Part(field, partField)
	for _, option := range options {
		field.Children(option.Element())
	}
	indicator := GlyphRender(GlyphChevronDown)
	recipe.Part(indicator, partIndicator)
	element.Children(field, indicator)
	return &RootComponent{element: element, field: field}
}

// Name sets the name the chosen value is submitted under.
func (selection *RootComponent) Name(name string) *RootComponent {
	selection.field.AddAttribute("name", name)
	return selection
}

// Placeholder adds a first, empty choice showing text, selected until the
// user picks another. With Required, the form refuses to submit it.
func (selection *RootComponent) Placeholder(text string) *RootComponent {
	placeholder := Div(Text(text)).Element()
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
func (selection *RootComponent) Id(identifier string) *RootComponent {
	selection.field.AddAttribute("id", identifier)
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
	recipe.Set(selection.element, KeyVariant, string(variant))
	return selection
}

// Size sets the select's height, padding and text size.
func (selection *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(selection.element, KeySize, string(size))
	return selection
}

// Palette sets the colour of the focus ring.
func (selection *RootComponent) Palette(palette Palette) *RootComponent {
	SetPalette(selection.element, palette)
	return selection
}

// Element returns the select's wrapper element.
func (selection *RootComponent) Element() *HtmlElement { return selection.element }

// Component returns the select for utility styles.
func (selection *RootComponent) Component() *Comp { return &Comp{El: selection.element} }
