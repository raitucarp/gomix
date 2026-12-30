package inline_edit

// ControlComponent groups the edit, submit and cancel buttons.
type ControlComponent struct {
	element  *HtmlElement
	triggers []*TriggerComponent
}

// Control renders a group of trigger buttons.
func Control(triggers ...*TriggerComponent) *ControlComponent {
	element := Div().Element()
	recipe.Part(element, partControl)
	for _, trigger := range triggers {
		element.Children(trigger.element)
	}
	return &ControlComponent{element: element, triggers: triggers}
}

// Element returns the control's element.
func (control *ControlComponent) Element() *HtmlElement { return control.element }

// TriggerComponent is a button that edits, saves or cancels.
type TriggerComponent struct {
	element *HtmlElement
}

// EditTrigger renders the button that starts editing, shown while the
// text is not being edited. Without children it shows a pencil.
func EditTrigger(children ...IsComponent) *TriggerComponent {
	return trigger(partEditTrigger, "Edit", Pencil, editTriggerBinding, children)
}

// SubmitTrigger renders the button that saves the edit, shown while
// editing. Without children it shows a check mark.
func SubmitTrigger(children ...IsComponent) *TriggerComponent {
	return trigger(partSubmitTrigger, "Save", GlyphCheck, submitTriggerBinding, children)
}

// CancelTrigger renders the button that discards the edit, shown while
// editing. Without children it shows a cross.
func CancelTrigger(children ...IsComponent) *TriggerComponent {
	return trigger(partCancelTrigger, "Cancel", GlyphClose, cancelTriggerBinding, children)
}

// trigger renders a trigger button, labelled by its children or, when it
// only shows a glyph, by label.
func trigger(part string, label string, glyph GlyphName, binding ScriptBinding, children []IsComponent) *TriggerComponent {
	element := Button().Type(ButtonTypeButton).Element()
	recipe.Part(element, part)
	if len(children) == 0 {
		element.Children(GlyphRender(glyph))
		element.Aria("label", label)
		element.AddAttributeBool("data-icon")
	}
	for _, child := range children {
		element.Children(child.Element())
	}
	element.AddAttributeBool("hidden") // shown once the script runs
	binding.Bind(element)
	return &TriggerComponent{element: element}
}

// Element returns the trigger's element.
func (trigger *TriggerComponent) Element() *HtmlElement { return trigger.element }
