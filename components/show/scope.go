package show

import (
	"github.com/raitucarp/gomix/addons/alpinejs"
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// ScopeComponent owns a piece of Alpine state for the shows, toggles and
// other bound components inside it.
type ScopeComponent struct {
	element *element.HtmlElement
}

// Scope declares state, a plain name such as "expanded", for its
// children, starting out as initial. Apps with their own Alpine data
// need no scope: bind to their state directly.
func Scope(state State, initial bool, children ...components.IsComponent) *ScopeComponent {
	element := element.Div(elements(children)...).Element()
	recipe.Part(element, partScope)
	alpinejs.Alpine(element).Data(map[string]bool{string(state): initial})
	return &ScopeComponent{element: element}
}

// Element returns the scope's element.
func (scope *ScopeComponent) Element() *element.HtmlElement { return scope.element }

// Component returns the scope for utility styles.
func (scope *ScopeComponent) Component() *components.Comp { return &components.Comp{El: scope.element} }
