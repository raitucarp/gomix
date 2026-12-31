package state

import (
	"github.com/raitucarp/gomix/addons/hyperscript"
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// Reactions are the ways a component changes as values change. Each
// method adds a hyperscript feature to the component's script.
type Reactions struct {
	script *hyperscript.Script
}

// State returns the reactions of component.
func State(component components.IsComponent) *Reactions {
	return &Reactions{script: hyperscript.HyperScript(component)}
}

// Element returns the element the reactions belong to.
func (reactions *Reactions) Element() *element.HtmlElement { return reactions.script.Element() }

// Component returns the element as a component, to go on styling it.
func (reactions *Reactions) Component() *components.Comp { return reactions.script.Component() }

// Render writes the element.
func (reactions *Reactions) Render() string { return reactions.script.Render() }

// block adds a feature that runs commands. A feature with no commands
// would do nothing, so none is added.
func (reactions *Reactions) block(feature func(commands ...hyperscript.Command) hyperscript.Feature, commands []hyperscript.Command) *Reactions {
	if !hasCommands(commands) {
		return reactions
	}
	reactions.script.Features(feature(commands...))
	return reactions
}

// hasCommands is whether commands holds one that does something.
func hasCommands(commands []hyperscript.Command) bool {
	for _, command := range commands {
		if command != nil && command.HyperscriptCommand() != "" {
			return true
		}
	}
	return false
}
