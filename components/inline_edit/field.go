package inline_edit

// fieldPart is the part that edits the text: an Input or a Textarea.
type fieldPart interface {
	IsComponent
	field() *HtmlElement
	setValue(value string)
}

// InputComponent edits single-line text.
type InputComponent struct {
	element *HtmlElement
}

// Input renders a one-line field for the text. Enter saves the edit.
func Input() *InputComponent {
	element := textInput()
	recipe.Part(element, partInput)
	fieldBinding.Bind(element)
	return &InputComponent{element: element}
}

func (input *InputComponent) field() *HtmlElement { return input.element }

func (input *InputComponent) setValue(value string) { input.element.AddAttribute("value", value) }

// Element returns the input's element.
func (input *InputComponent) Element() *HtmlElement { return input.element }

// textInput renders an input element of type text. This package names its
// own part Input, which hides the element constructor of that name.
func textInput() *HtmlElement {
	element := Span().Element()
	element.ChangeTagName("input")
	element.AddAttribute("type", "text")
	return element
}

// TextareaComponent edits text of several lines.
type TextareaComponent struct {
	element *HtmlElement
}

// Textarea renders a multi-line field for the text. Enter starts a new
// line; Ctrl or Cmd with Enter saves the edit.
func Textarea() *TextareaComponent {
	element := TextArea().Rows(3).Element()
	recipe.Part(element, partTextarea)
	fieldBinding.Bind(element)
	return &TextareaComponent{element: element}
}

func (textarea *TextareaComponent) field() *HtmlElement { return textarea.element }

func (textarea *TextareaComponent) setValue(value string) {
	node := textarea.element.GetNode()
	for child := node.FirstChild; child != nil; child = node.FirstChild {
		node.RemoveChild(child)
	}
	textarea.element.Children(Text(value))
}

// Element returns the textarea's element.
func (textarea *TextareaComponent) Element() *HtmlElement { return textarea.element }
