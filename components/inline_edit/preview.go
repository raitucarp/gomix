package inline_edit

import "github.com/raitucarp/gomix/element"

// PreviewComponent shows the saved text while it is not being edited.
type PreviewComponent struct {
	element *element.HtmlElement
}

// Preview renders the text the inline edit shows until it is edited. The
// inline edit fills it with its value, or its placeholder.
func Preview() *PreviewComponent {
	element := element.Span().Element()
	recipe.Part(element, partPreview)
	element.AddAttributeBool("hidden") // shown once the script runs
	previewBinding.Bind(element)
	return &PreviewComponent{element: element}
}

// Element returns the preview's element.
func (preview *PreviewComponent) Element() *element.HtmlElement { return preview.element }
