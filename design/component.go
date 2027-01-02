package design

import (
	"fmt"

	"github.com/raitucarp/gomix/components/ui"
)

// componentStyle is a component's recipe options in a design system.
type componentStyle struct {
	name    string
	options []ui.RecipeOption
	// derived keeps the recipe the options derive, for every page and
	// every design system the param is part of.
	derived *derivedRecipe
}

// Component changes the look of the component whose recipe is named name,
// such as "button" or "card", with recipe options: new variants, compound
// variants, base styles and defaults. Inside an element a design system
// is applied to, every option but RecipeDefault takes effect; with
// UseDesignSystem, all of them do.
func Component(name string, options ...ui.RecipeOption) Param {
	style := componentStyle{name: name, options: options, derived: &derivedRecipe{}}
	return paramFunction(func(parts *parts) {
		parts.components = append(parts.components, style)
	})
}

// recipe returns the component's recipe with the options applied, without
// registering it: the same recipe for every page, until the component's
// registered recipe is replaced.
func (style componentStyle) recipe() *ui.Recipe {
	registered, found := ui.RecipeByName(style.name)
	if !found {
		panic(fmt.Sprintf("design: no component recipe is named %q", style.name))
	}
	return style.derived.of(registered, style.options)
}
