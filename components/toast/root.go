package toast

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/button"
	"github.com/raitucarp/gomix/components/close_button"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"strconv"
	"time"
)

// RootComponent is a toast.
type RootComponent struct {
	element *element.HtmlElement
	options options
}

// Root renders an info toast titled title, which leaves after
// five seconds. Rendered inside a Toaster, the toaster times it;
// anywhere else it stays.
func Root(title string) *RootComponent {
	element := element.Div().Element()
	recipe.Part(element, ui.RootPart)
	element.Aria("atomic", "true")
	toast := &RootComponent{
		element: element,
		options: options{Title: title, Type: TypeInfo, Duration: defaultDuration.Milliseconds()},
	}
	toast.render()
	return toast
}

// Description adds a line of detail under the title.
func (toast *RootComponent) Description(text string) *RootComponent {
	toast.options.Description = text
	toast.render()
	return toast
}

// Type sets what the toast reports. A loading toast stays until closed,
// unless Duration is set after it.
func (toast *RootComponent) Type(toastType Type) *RootComponent {
	toast.options.Type = toastType
	if toastType == TypeLoading {
		toast.options.Duration = 0
	}
	toast.render()
	return toast
}

// Duration sets how long the toast stays.
func (toast *RootComponent) Duration(duration time.Duration) *RootComponent {
	toast.options.Duration = duration.Milliseconds()
	toast.render()
	return toast
}

// Persistent keeps the toast until it is closed.
func (toast *RootComponent) Persistent() *RootComponent {
	return toast.Duration(0)
}

// Closable adds a close button.
func (toast *RootComponent) Closable() *RootComponent {
	toast.options.Closable = true
	toast.render()
	return toast
}

// Action adds a button labelled label that closes the toast and sends a
// DOM event named event from the window, such as "undo-delete", which the
// page handles: in Alpine, @undo-delete.window="...".
func (toast *RootComponent) Action(label string, event string) *RootComponent {
	toast.options.Action = &action{Label: label, Event: event}
	toast.render()
	return toast
}

// render rebuilds the toast's markup from its options.
func (toast *RootComponent) render() {
	element := toast.element
	node := element.GetNode()
	for child := node.FirstChild; child != nil; child = node.FirstChild {
		node.RemoveChild(child)
	}
	element.AddAttribute("data-type", string(toast.options.Type))
	element.AddAttribute("data-duration", strconv.FormatInt(toast.options.Duration, 10))
	element.Role(toast.options.Type.role())

	fill(element, []Type{toast.options.Type}, toast.options)
}

// fill gives a toast its parts: an indicator holding the glyphs of
// glyphTypes, the title and description, and the action and close
// buttons the options ask for.
func fill(theElement *element.HtmlElement, glyphTypes []Type, toastOptions options) {
	indicator := element.Span().Element()
	recipe.Part(indicator, partIndicator)
	indicator.Aria("hidden", "true")
	for _, glyphType := range glyphTypes {
		indicator.Children(glyphType.indicator())
	}

	title := element.Div(element.Text(toastOptions.Title)).Element()
	recipe.Part(title, partTitle)
	content := element.Div(title).Element()
	recipe.Part(content, partContent)
	if toastOptions.Description != "" {
		description := element.Div(element.Text(toastOptions.Description)).Element()
		recipe.Part(description, partDescription)
		content.Children(description)
	}
	theElement.Children(indicator, content)

	if toastOptions.Action != nil {
		button := button.Root(element.Text(toastOptions.Action.Label)).Variant(button.Outline).Size(button.SizeXs).Element()
		button.AddAttribute(actionAttribute, toastOptions.Action.Event)
		theElement.Children(button)
	}
	if toastOptions.Closable {
		button := close_button.Root().Size(close_button.SizeXs).Element()
		button.AddAttributeBool(closeAttribute)
		theElement.Children(button)
	}
}

// Element returns the toast's element.
func (toast *RootComponent) Element() *element.HtmlElement { return toast.element }

// Component returns the toast for utility styles.
func (toast *RootComponent) Component() *components.Comp { return &components.Comp{El: toast.element} }
