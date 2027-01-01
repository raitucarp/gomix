package button

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/spinner"
	"github.com/raitucarp/gomix/element"
)

// render writes the button's state to its element: the tag, the
// attributes that depend on more than one option, and the children.
func (button *RootComponent) render() {
	button.renderAttributes()
	button.renderChildren()
}

func (button *RootComponent) renderAttributes() {
	element := button.element
	inactive := button.disabled || button.loading
	for _, attribute := range []string{"type", "href", "disabled", "aria-disabled", "aria-busy", "data-loading"} {
		element.RemoveAttribute(attribute)
	}

	if button.link {
		element.ChangeTagName("a")
		if inactive {
			element.Aria("disabled", "true")
		} else {
			element.AddAttribute("href", button.href)
		}
	} else {
		element.ChangeTagName("button")
		element.AddAttribute("type", string(button.buttonType))
		if inactive {
			element.AddAttributeBool("disabled")
		}
	}

	if button.loading {
		element.AddAttributeBool("data-loading")
		element.Aria("busy", "true")
	}
}

// renderChildren lays out the label, icons and spinner. While loading
// with loading text, the spinner and that text replace the label; while
// loading without it, the spinner covers the label, which keeps its place
// so the button does not change size.
func (button *RootComponent) renderChildren() {
	node := button.element.GetNode()
	for child := node.FirstChild; child != nil; child = node.FirstChild {
		node.RemoveChild(child)
	}

	label := button.label()
	switch {
	case button.loading && button.loadingText != "":
		text := element.Text(button.loadingText)
		if button.spinnerPlacement == SpinnerPlacementEnd {
			button.element.Children(text, button.spinner())
		} else {
			button.element.Children(button.spinner(), text)
		}
	case button.loading:
		content := element.Span(label...).Element()
		recipe.Part(content, partContent)
		overlay := element.Span(button.spinner()).Element()
		recipe.Part(overlay, partOverlay)
		button.element.Children(content, overlay)
	default:
		button.element.Children(label...)
	}
}

// label is the button's children between its icons, detached from
// wherever an earlier render put them.
func (button *RootComponent) label() []element.IsElement {
	var components []components.IsComponent
	if button.startIcon != nil {
		components = append(components, button.startIcon)
	}
	components = append(components, button.children...)
	if button.endIcon != nil {
		components = append(components, button.endIcon)
	}
	label := make([]element.IsElement, len(components))
	for index, component := range components {
		element := component.Element()
		if node := element.GetNode(); node.Parent != nil {
			node.Parent.RemoveChild(node)
		}
		label[index] = element
	}
	return label
}

// spinner is the spinner shown while loading, sized to the text and
// hidden from assistive technology, since the button says it is busy.
func (button *RootComponent) spinner() *element.HtmlElement {
	spinner := spinner.Root().Size(spinner.SizeInherit).Element()
	spinner.RemoveAttribute("role")
	spinner.RemoveAttribute("aria-label")
	spinner.Aria("hidden", "true")
	return spinner
}
