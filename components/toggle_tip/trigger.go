package toggle_tip

// TriggerComponent is the button that shows and hides the tip.
type TriggerComponent struct {
	element *HtmlElement
}

// Trigger renders the button that toggles the tip. With no children it
// shows an info glyph and is named "More information".
func Trigger(children ...IsComponent) *TriggerComponent {
	element := Button().Type(ButtonTypeButton).Element()
	recipe.Part(element, partTrigger)
	if len(children) == 0 {
		element.Children(GlyphRender(GlyphInfo))
		element.AriaTranslation("label", Messages.MoreInformation())
	}
	for _, child := range children {
		element.Children(child.Element())
	}
	return &TriggerComponent{element: element}
}

// Label sets the button's accessible name, needed when it shows only a
// glyph.
func (trigger *TriggerComponent) Label(label string) *TriggerComponent {
	trigger.element.Aria("label", label)
	return trigger
}

// Element returns the trigger's element.
func (trigger *TriggerComponent) Element() *HtmlElement { return trigger.element }

// Component returns the trigger for utility styles.
func (trigger *TriggerComponent) Component() *Comp { return &Comp{El: trigger.element} }
