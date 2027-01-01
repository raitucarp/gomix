package toast

import (
	"encoding/json"
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// TriggerComponent is an element that creates a toast when clicked.
type TriggerComponent struct {
	element *element.HtmlElement
}

// Trigger makes trigger, such as a Button, create toast in the page's
// Toaster each time it is clicked. The toast is built in Go and carried
// in the page, so it needs no request.
func Trigger(trigger components.IsComponent, toast *RootComponent) *TriggerComponent {
	element := trigger.Element()
	detail, err := json.Marshal(toast.options)
	if err != nil {
		panic("gomix: toast options cannot be encoded: " + err.Error())
	}
	element.AddAttribute(triggerAttribute, string(detail))
	return &TriggerComponent{element: element}
}

// Element returns the trigger's element.
func (trigger *TriggerComponent) Element() *element.HtmlElement { return trigger.element }
