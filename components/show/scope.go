package show

// ScopeComponent owns a piece of Alpine state for the shows, toggles and
// other bound components inside it.
type ScopeComponent struct {
	element *HtmlElement
}

// Scope declares state, a plain name such as "expanded", for its
// children, starting out as initial. Apps with their own Alpine data
// need no scope: bind to their state directly.
func Scope(state State, initial bool, children ...IsComponent) *ScopeComponent {
	element := Div(elements(children)...).Element()
	recipe.Part(element, partScope)
	Alpine(element).Data(map[string]bool{string(state): initial})
	return &ScopeComponent{element: element}
}

// Element returns the scope's element.
func (scope *ScopeComponent) Element() *HtmlElement { return scope.element }

// Component returns the scope for utility styles.
func (scope *ScopeComponent) Component() *Comp { return &Comp{El: scope.element} }
