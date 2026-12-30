package design

import (
	"fmt"

	"github.com/raitucarp/gomix/components/ui"
)

// componentStyle is a component's recipe options in a design system.
type componentStyle struct {
	name    string
	options []ui.RecipeOption
}

// Component changes the look of the component whose recipe is named name,
// such as "button" or "card", with recipe options: new variants, compound
// variants, base styles and defaults. Inside an element a design system
// is applied to, every option but RecipeDefault takes effect; with
// UseDesignSystem, all of them do.
func Component(name string, options ...ui.RecipeOption) Param {
	return paramFunction(func(parts *parts) {
		parts.components = append(parts.components, componentStyle{name: name, options: options})
	})
}

// recipe returns the component's recipe with the options applied, without
// registering it.
func (style componentStyle) recipe() *ui.Recipe {
	registered, found := ui.RecipeByName(style.name)
	if !found {
		panic(fmt.Sprintf("design: no component recipe is named %q", style.name))
	}
	return registered.Derive(style.options...)
}
