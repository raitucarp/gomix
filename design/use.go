package design

import (
	"github.com/raitucarp/gomix"
	"github.com/raitucarp/gomix/components/ui"
)

// UseDesignSystem applies a design system to every page of an app, or,
// given to PageAt, to that page: its theme styles the page, its roles,
// palette and modes go on the root, and its components' looks replace the
// registered ones, defaults included.
func UseDesignSystem(definition *Definition) gomix.AppParam {
	return func(app *gomix.Application) (gomix.Scope, func(params ...any)) {
		scope, apply := gomix.Theme(definition.Theme())(app)
		return scope, func(params ...any) {
			definition.extendComponents()
			apply(params...)
		}
	}
}

// extendComponents registers the design system's component looks in
// place of the components' own, once.
func (definition *Definition) extendComponents() {
	definition.build()
	definition.extended.Do(func() {
		for _, component := range definition.parts.components {
			registered, found := ui.RecipeByName(component.name)
			if !found {
				panic("design: no component recipe is named " + component.name)
			}
			registered.Extend(component.options...)
		}
	})
}
