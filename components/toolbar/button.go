package toolbar

// buttonTag is the element a toolbar button renders as. The package
// declares its own Button, so it builds the element by tag name.
const buttonTag = "button"

// ButtonComponent is a button in a toolbar.
type ButtonComponent struct {
	element *HtmlElement
}

// Button renders a toolbar button around children.
func Button(children ...IsComponent) *ButtonComponent {
	element := Span().Element()
	element.ChangeTagName(buttonTag)
	element.AddAttribute("type", buttonTag)
	recipe.Part(element, partButton)
	RovingItem(element)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &ButtonComponent{element: element}
}

// Label names a button whose content is an icon, as in "Bold".
func (button *ButtonComponent) Label(label string) *ButtonComponent {
	button.element.Aria("label", label)
	return button
}

// Pressed shows the button as switched on, as a formatting toggle that
// applies to the current selection.
func (button *ButtonComponent) Pressed() *ButtonComponent {
	button.element.Aria("pressed", "true")
	return button
}

// Disabled disables the button: it cannot be pressed and the arrow keys
// skip it.
func (button *ButtonComponent) Disabled() *ButtonComponent {
	button.element.AddAttributeBool("disabled")
	return button
}

// Element returns the button's element.
func (button *ButtonComponent) Element() *HtmlElement { return button.element }
