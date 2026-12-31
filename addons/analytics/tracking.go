package analytics

import (
	"encoding/json"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// Tracking writes the event a component sends to every provider the page
// loads, made with Analytics.
type Tracking struct {
	element    *element.HtmlElement
	properties map[PropertyName]string
}

// Analytics returns a builder for the event a component sends: a button
// or a link sends it when clicked, a form when submitted.
//
//	Analytics(Button(Text("Start free trial"))).
//		Event(EventSignUp).
//		Property(Plan, "team")
//
// The event goes to every provider the page loads, once the visitor's
// choices allow them to load: a goal in Plausible, an event in Umami and
// Google Analytics, a hit to the first-party beacon.
func Analytics(component components.IsComponent) *Tracking {
	return &Tracking{element: component.Element()}
}

// Event names the event the component sends.
func (tracking *Tracking) Event(name EventName) *Tracking {
	tracking.element.AddAttribute(eventAttribute, string(name))
	return tracking
}

// Property adds a detail to the event, such as the plan signed up for.
// Each name holds one value; a second Property of the same name replaces
// the first. Keep personal data out: no names, addresses or emails.
func (tracking *Tracking) Property(name PropertyName, value string) *Tracking {
	if tracking.properties == nil {
		tracking.properties = map[PropertyName]string{}
	}
	tracking.properties[name] = value
	written, _ := json.Marshal(tracking.properties)
	tracking.element.AddAttribute(propertiesAttribute, string(written))
	return tracking
}

// Element is the component's element, with the event's attributes.
func (tracking *Tracking) Element() *element.HtmlElement { return tracking.element }

// Render writes the component.
func (tracking *Tracking) Render() string { return components.Render(tracking) }

// OpensConsentBanner makes the component, a button, show the consent
// banner again, so the visitor can change their answer at any time. Put
// one where readers look for it, such as the footer.
func (tracking *Tracking) OpensConsentBanner() *Tracking {
	tracking.element.AddAttributeBool(opensBannerAttribute)
	return tracking
}
