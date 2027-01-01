package file_upload

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/glyph"
	"github.com/raitucarp/gomix/components/internal/messages"
	"github.com/raitucarp/gomix/element"
)

// DropzoneComponent is the area that takes dropped files and opens the
// file picker when clicked.
type DropzoneComponent struct {
	element *element.HtmlElement
}

// Dropzone renders the drop area. Without children it shows an upload
// icon, "Drag and drop files here" and "or click to browse".
func Dropzone(children ...components.IsComponent) *DropzoneComponent {
	element := labelElement()
	recipe.Part(element, partDropzone)
	dropzoneBinding.Bind(element)
	if len(children) == 0 {
		children = defaultDropzoneContent()
	}
	for _, child := range children {
		element.Children(child.Element())
	}
	return &DropzoneComponent{element: element}
}

// defaultDropzoneContent is what a drop area shows without children.
func defaultDropzoneContent() []components.IsComponent {
	icon := element.Span(glyph.Render(glyph.CloudUpload)).Element()
	recipe.Part(icon, partDropzoneIcon)
	icon.Aria("hidden", "true")
	return []components.IsComponent{icon, dropzoneLine(partDropzoneText, element.Translation(messages.Messages.DropFilesHere())), dropzoneLine(partDropzoneHint, element.Translation(messages.Messages.OrClickToBrowse()))}
}

// DropzoneText renders the main line of a drop area.
func DropzoneText(text string) components.IsComponent {
	return dropzoneLine(partDropzoneText, element.Text(text))
}

// DropzoneHint renders a quieter line of a drop area, e.g. the accepted
// types and the size limit.
func DropzoneHint(text string) components.IsComponent {
	return dropzoneLine(partDropzoneHint, element.Text(text))
}

// dropzoneLine renders a line of a drop area as part.
func dropzoneLine(part string, words components.IsComponent) components.IsComponent {
	element := element.Span(words).Element()
	recipe.Part(element, part)
	return element
}

// Element returns the drop area's element.
func (dropzone *DropzoneComponent) Element() *element.HtmlElement { return dropzone.element }
