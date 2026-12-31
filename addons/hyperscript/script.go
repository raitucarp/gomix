package hyperscript

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// scriptAttribute is the attribute hyperscript reads an element's features
// from.
const scriptAttribute = "_"

// HyperScript returns the script of component, to add features to it.
func HyperScript(component components.IsComponent) *Script {
	return &Script{element: component.Element()}
}

// Script is the hyperscript of one element.
type Script struct {
	element *element.HtmlElement
}

// Element returns the element the script belongs to.
func (script *Script) Element() *element.HtmlElement { return script.element }

// Component returns the element as a component, to go on styling it.
func (script *Script) Component() *components.Comp { return &components.Comp{El: script.element} }

// Render writes the element, as a page writes it.
func (script *Script) Render() string { return components.Render(script.Component()) }

// Features adds features to the element's script, after those it has.
func (script *Script) Features(parts ...Feature) *Script {
	written := features(parts)
	if written == "" {
		return script
	}
	existing := script.element.GetAttribute(scriptAttribute)
	if existing != "" {
		written = existing + "\n" + written
	}
	script.element.AddAttribute(scriptAttribute, written)
	return script
}

// On runs commands each time handler's event happens.
func (script *Script) On(handler Handler, commands ...Command) *Script {
	return script.Features(On(handler, commands...))
}

// Init runs commands once, when hyperscript starts the element.
func (script *Script) Init(commands ...Command) *Script {
	return script.Features(Init(commands...))
}

// Live runs commands now and again whenever a value they read changes.
func (script *Script) Live(commands ...Command) *Script {
	return script.Features(Live(commands...))
}

// When runs commands whenever watched changes.
func (script *Script) When(watched Expression, commands ...Command) *Script {
	return script.Features(When(watched, commands...))
}

// Bind keeps place equal to the element's value, both ways.
func (script *Script) Bind(place Assignable) *Script {
	return script.Features(Bind(place, Me()))
}

// Install gives the element behavior, with arguments for its parameters.
func (script *Script) Install(behavior *Behavior, arguments ...Expression) *Script {
	return script.Features(behavior.Install(arguments...))
}

// Definitions is a script of its own on the page, for features no single
// element owns: functions, behaviors, workers, sockets and event sources.
func Definitions(parts ...Feature) components.IsComponent {
	tag := element.Script().Type("text/hyperscript").Content("\n" + features(parts) + "\n")
	return &components.Comp{El: tag.Element()}
}
