package design

import (
	"sync"

	"github.com/raitucarp/gomix/theme"
)

// registry holds every built design system, by slug and by theme, so a
// page's stylesheet can find the ones it uses.
var registry = struct {
	sync.RWMutex
	bySlug  map[string]*Definition
	byTheme map[*theme.Theme]*Definition
}{bySlug: map[string]*Definition{}, byTheme: map[*theme.Theme]*Definition{}}

// register adds a built design system to the registry.
func register(definition *Definition) {
	registry.Lock()
	defer registry.Unlock()
	registry.bySlug[definition.Slug()] = definition
	registry.byTheme[definition.theme] = definition
}

// bySlug returns the design system registered under slug.
func bySlug(slug string) (*Definition, bool) {
	registry.RLock()
	defer registry.RUnlock()
	definition, found := registry.bySlug[slug]
	return definition, found
}

// byTheme returns the design system whose theme is styled.
func byTheme(styled *theme.Theme) (*Definition, bool) {
	registry.RLock()
	defer registry.RUnlock()
	definition, found := registry.byTheme[styled]
	return definition, found
}
