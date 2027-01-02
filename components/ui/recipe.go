package ui

import (
	"maps"
	"slices"

	"github.com/raitucarp/gomix/styles"
)

// RootPart is the part a component's outermost element plays. A recipe's
// root part has the class gomix-<name>; any other part has
// gomix-<name>__<part>.
const RootPart = "root"

// Recipe is the default styling of a component: base styles per part,
// variants chosen by data attributes on the root part, compound variants
// for combinations of them, and default variant values.
//
// Variant attributes set on the root (data-variant, data-size, ...) apply
// to every part inside it: a variant's rule for a part selects the part
// inside a root with the value, or carrying the value itself.
type Recipe struct {
	name      string
	base      []PartProps
	variants  []variantStyle
	compounds []compoundStyle
	defaults  map[VariantKey]string
	keys      []VariantKey
	// implicit holds the keys whose default is not written on a
	// component; see RecipeImplicitDefault.
	implicit map[VariantKey]bool
	// classesOnly drops the data-scope and data-part attributes of the
	// recipe's parts; see RecipeClassesOnly.
	classesOnly bool
}

// VariantKey names a variant axis of a recipe, rendered as data-<key> on
// the component's root.
type VariantKey string

// Variant keys shared across components.
const (
	KeyVariant     VariantKey = "variant"
	KeySize        VariantKey = "size"
	KeyOrientation VariantKey = "orientation"
)

// PartProps are the styles of one part of a component.
type PartProps struct {
	part  string
	props []styles.ApplyProp
}

type variantStyle struct {
	key   VariantKey
	value string
	parts []PartProps
}

type compoundStyle struct {
	when  map[VariantKey]string
	parts []PartProps
}

// RecipeOption configures a recipe.
type RecipeOption func(r *Recipe)

// PartStyle styles part with props. Props may hold variants (Hover, Md,
// Dark, ...), which apply to the part.
func PartStyle(part string, props ...styles.ApplyProp) PartProps {
	return PartProps{part: part, props: props}
}

// RootStyle styles the root part with props.
func RootStyle(props ...styles.ApplyProp) PartProps {
	return PartStyle(RootPart, props...)
}

// RecipeBase adds styles every instance gets.
func RecipeBase(parts ...PartProps) RecipeOption {
	return func(r *Recipe) { r.base = append(r.base, parts...) }
}

// RecipeVariant adds the styles for data-<key>="<value>" on the root part.
func RecipeVariant(key VariantKey, value string, parts ...PartProps) RecipeOption {
	return func(r *Recipe) {
		r.addKey(key)
		r.variants = append(r.variants, variantStyle{key: key, value: value, parts: parts})
	}
}

// RecipeCompound adds styles for when every key in when has its value.
func RecipeCompound(when map[VariantKey]string, parts ...PartProps) RecipeOption {
	return func(r *Recipe) {
		for _, key := range slices.Sorted(maps.Keys(when)) {
			r.addKey(key)
		}
		r.compounds = append(r.compounds, compoundStyle{when: maps.Clone(when), parts: parts})
	}
}

// RecipeDefault sets the value key has when a component does not choose
// one.
func RecipeDefault(key VariantKey, value string) RecipeOption {
	return func(r *Recipe) {
		r.addKey(key)
		r.defaults[key] = value
	}
}

// NewRecipe creates a recipe and registers it under name, replacing any
// recipe registered under that name before.
func NewRecipe(name string, opts ...RecipeOption) *Recipe {
	r := &Recipe{name: name, defaults: map[VariantKey]string{}, implicit: map[VariantKey]bool{}}
	for _, opt := range opts {
		opt(r)
	}
	register(r)
	return r
}

// Extend returns a copy of the recipe with opts applied and registers it in
// place of the original, so an app can tune a component's look without
// forking it.
func (r *Recipe) Extend(opts ...RecipeOption) *Recipe {
	extended := r.Derive(opts...)
	register(extended)
	return extended
}

// Derive returns a copy of the recipe with opts applied, leaving the
// registered recipe as it is: a design system styles a component inside
// its own scope this way (see CSSWithin).
func (r *Recipe) Derive(opts ...RecipeOption) *Recipe {
	derived := &Recipe{
		name:      r.name,
		base:      slices.Clone(r.base),
		variants:  slices.Clone(r.variants),
		compounds: slices.Clone(r.compounds),
		defaults:  maps.Clone(r.defaults),
		keys:      slices.Clone(r.keys),
		implicit:  maps.Clone(r.implicit),

		classesOnly: r.classesOnly,
	}
	for _, opt := range opts {
		opt(derived)
	}
	return derived
}

// Name returns the recipe's name.
func (r *Recipe) Name() string { return r.name }

// Keys returns the variant keys the recipe uses, in declaration order.
func (r *Recipe) Keys() []VariantKey { return slices.Clone(r.keys) }

// Values returns the values a recipe styles for a variant key, in the
// order they were declared, each once.
func (r *Recipe) Values(key VariantKey) []string {
	var values []string
	for _, variant := range r.variants {
		if variant.key == key && !slices.Contains(values, variant.value) {
			values = append(values, variant.value)
		}
	}
	return values
}

// Default returns the default value of a variant key, or "".
func (r *Recipe) Default(key VariantKey) string { return r.defaults[key] }

func (r *Recipe) addKey(key VariantKey) {
	if !slices.Contains(r.keys, key) {
		r.keys = append(r.keys, key)
	}
}
