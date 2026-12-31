package file_upload

// TriggerComponent is a button-like label that opens the file picker.
type TriggerComponent struct {
	element *HtmlElement
}

// Trigger renders a button that opens the file picker. Without children it
// shows an upload icon and "Choose files".
func Trigger(children ...IsComponent) *TriggerComponent {
	element := labelElement()
	recipe.Part(element, partTrigger)
	if len(children) == 0 {
		element.Children(GlyphRender(GlyphUpload), Translation(Messages.ChooseFiles()))
	}
	for _, child := range children {
		element.Children(child.Element())
	}
	return &TriggerComponent{element: element}
}

// Element returns the trigger's element.
func (trigger *TriggerComponent) Element() *HtmlElement { return trigger.element }

// ClearTriggerComponent is a button that removes every chosen file.
type ClearTriggerComponent struct {
	element *HtmlElement
}

// ClearTrigger renders a button, shown once files are chosen, that removes
// them all. Without children it reads "Remove all".
func ClearTrigger(children ...IsComponent) *ClearTriggerComponent {
	element := Button().Type(ButtonTypeButton).Element()
	recipe.Part(element, partClearTrigger)
	if len(children) == 0 {
		element.Children(Translation(Messages.RemoveAll()))
	}
	for _, child := range children {
		element.Children(child.Element())
	}
	element.AddAttributeBool("hidden") // shown once files are chosen
	clearTriggerBinding.Bind(element)
	return &ClearTriggerComponent{element: element}
}

// Element returns the clear trigger's element.
func (trigger *ClearTriggerComponent) Element() *HtmlElement { return trigger.element }
