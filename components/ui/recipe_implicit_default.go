package ui

// RecipeImplicitDefault sets the value key has when a component does not
// choose one, as RecipeDefault does, without writing it on the component:
// the recipe styles a root without data-<key> as if it had value. It suits
// a key whose variants style the root part alone, such as an icon's size,
// whose attribute would otherwise repeat on every icon of a page.
//
// A key that styles another part, or takes part in a compound variant, is
// still written, as RecipeDefault writes it: a part cannot tell its own
// root's unwritten default from that of a component around it.
func RecipeImplicitDefault(key VariantKey, value string) RecipeOption {
	return func(r *Recipe) {
		r.addKey(key)
		r.defaults[key] = value
		r.implicit[key] = true
	}
}

// unwritten reports whether the default of key is left off components.
func (r *Recipe) unwritten(key VariantKey) bool {
	if !r.implicit[key] {
		return false
	}
	for _, variant := range r.variants {
		if variant.key != key {
			continue
		}
		for _, part := range variant.parts {
			if part.part != RootPart {
				return false
			}
		}
	}
	for _, compound := range r.compounds {
		if _, used := compound.when[key]; used {
			return false
		}
	}
	return true
}
