package file_upload

// DropzoneComponent is the area that takes dropped files and opens the
// file picker when clicked.
type DropzoneComponent struct {
	element *HtmlElement
}

// Dropzone renders the drop area. Without children it shows an upload
// icon, "Drag and drop files here" and "or click to browse".
func Dropzone(children ...IsComponent) *DropzoneComponent {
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
func defaultDropzoneContent() []IsComponent {
	icon := Span(GlyphRender(CloudUpload)).Element()
	recipe.Part(icon, partDropzoneIcon)
	icon.Aria("hidden", "true")
	return []IsComponent{icon, DropzoneText("Drag and drop files here"), DropzoneHint("or click to browse")}
}

// DropzoneText renders the main line of a drop area.
func DropzoneText(text string) IsComponent {
	element := Span(Text(text)).Element()
	recipe.Part(element, partDropzoneText)
	return element
}

// DropzoneHint renders a quieter line of a drop area, e.g. the accepted
// types and the size limit.
func DropzoneHint(text string) IsComponent {
	element := Span(Text(text)).Element()
	recipe.Part(element, partDropzoneHint)
	return element
}

// Element returns the drop area's element.
func (dropzone *DropzoneComponent) Element() *HtmlElement { return dropzone.element }
