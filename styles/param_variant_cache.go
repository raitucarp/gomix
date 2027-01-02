package styles

import "github.com/raitucarp/gomix/internal/boundedcache"

// paramVariantLimit is how many bytes of names and templates each cache of
// concrete variants holds in each of its two generations: tens of
// thousands of arguments, far more than the pages of a site use between
// two renders of any of them, while a server whose pages make a new
// argument for every request, such as a record's id in Data, cannot make
// the caches grow without end.
const paramVariantLimit = 4 << 20

// paramVariant is a concrete variant: the template a parameterized
// variant's argument fills, the name it goes by in data-style-<name>
// attributes, and the parameterized variant it fills.
type paramVariant struct {
	name     string
	template StyleVariant
	base     StyleVariant
}

// weighParamVariant weighs a concrete variant by the bytes of its name and
// template; its base is one of the package's variants.
func weighParamVariant[Key any](_ Key, variant paramVariant) int {
	return len(variant.name) + len(variant.template)
}

// paramVariantsByName maps each concrete variant's name back to it, for
// the CSS extracted from an element's data-style-<name> attributes, and
// paramVariantsByTemplate maps its template to it, for the name an
// element's styles are written under.
//
// A concrete variant is remembered each time its argument fills it, as
// every element styled with it is made, and each time its name is looked
// up, as every page holding such an element is styled, so the variants in
// use stay while those of arguments no longer made are forgotten. Its name
// is a hash of its argument, so the same argument always makes the same
// name, and a forgotten variant is remembered again, under that name, the
// next time an element is styled with it. Only an element made once and
// kept, whose page is not styled while more than twice the limit of other
// arguments are made, would find its variant forgotten and its rule left
// out.
var (
	paramVariantsByName     = boundedcache.New(paramVariantLimit, weighParamVariant[string])
	paramVariantsByTemplate = boundedcache.New(paramVariantLimit, weighParamVariant[StyleVariant])
)

// rememberParamVariant remembers a concrete variant by its name and by its
// template.
func rememberParamVariant(variant paramVariant) {
	paramVariantsByName.Put(variant.name, variant)
	paramVariantsByTemplate.Put(variant.template, variant)
}

// paramVariantByName returns the concrete variant named name.
func paramVariantByName(name string) (paramVariant, bool) {
	return paramVariantsByName.Get(name)
}

// paramVariantOf returns the concrete variant whose template is v.
func paramVariantOf(v StyleVariant) (paramVariant, bool) {
	return paramVariantsByTemplate.Get(v)
}
