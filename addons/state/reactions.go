package state

import (
	"strings"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// script is the attribute hyperscript reads its features from.
const script = "_"

// Reactions are the ways a component changes as values change. Each
// method adds a hyperscript feature to the component's script.
type Reactions struct {
	element *element.HtmlElement
}

// State returns the reactions of component.
func State(component components.IsComponent) *Reactions {
	return &Reactions{element: component.Element()}
}

// Element returns the element the reactions belong to.
func (reactions *Reactions) Element() *element.HtmlElement { return reactions.element }

// Component returns the element as a component, to go on styling it.
func (reactions *Reactions) Component() *components.Comp {
	return &components.Comp{El: reactions.element}
}

// Render writes the element.
func (reactions *Reactions) Render() string { return reactions.element.Render() }

// feature adds a feature to the element's script, after those it has.
func (reactions *Reactions) feature(feature string) *Reactions {
	features := reactions.element.GetAttribute(script)
	if features != "" {
		features += "\n"
	}
	reactions.element.AddAttribute(script, features+feature)
	return reactions
}

// block adds a feature that runs changes, closed with end. A feature
// with no changes would do nothing, so none is added.
func (reactions *Reactions) block(opening string, changes []Change) *Reactions {
	written := commands(changes)
	if written == "" {
		return reactions
	}
	return reactions.feature(opening + " " + written + " end")
}

// commands joins changes into hyperscript commands, run one after
// another.
func commands(changes []Change) string {
	written := make([]string, 0, len(changes))
	for _, change := range changes {
		if change.command != "" {
			written = append(written, change.command)
		}
	}
	return strings.Join(written, " then ")
}
