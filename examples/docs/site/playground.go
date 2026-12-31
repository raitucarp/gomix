package site

import (
	"reflect"
	"strings"
	"unicode"
)

// playground is a live component whose variants a reader picks: each pick
// restyles the preview and adds its method to the code beneath it.
type playground struct {
	// source is the code of the component as its first example builds it.
	source string
	render func() IsComponent
	axes   []playgroundAxis
	// combinations hold the component rendered for every set of choices
	// when its axes come from shortcuts, which can change more than an
	// attribute; nil when the axes are recipe variants.
	combinations []playgroundCombination
}

// playgroundAxis is one choice a reader makes: a variant key of the
// component's recipe, or its palette.
type playgroundAxis struct {
	// attribute is what the choice sets on the component: data-size,
	// data-variant or data-palette.
	attribute string
	label     string
	choices   []playgroundChoice
	// chosen is the value the component starts with; "" when it takes it
	// from the page, as a palette does, or is as its code writes it.
	chosen string
	// unset names the choice of leaving the value unset, offered when
	// chosen is "".
	unset string
}

// playgroundChoice is one value of an axis and the method that picks it,
// with the arguments it is called with, written as code, when it takes
// any.
type playgroundChoice struct {
	value     string
	method    string
	arguments string
	// apply calls the method on a component, for a choice that takes
	// arguments; a choice without one is called by its name.
	apply func(reflect.Value) reflect.Value
}

// palettes are the colour scales a playground offers.
var palettes = []Palette{
	PaletteGray, PaletteRed, PaletteOrange, PaletteYellow, PaletteGreen,
	PaletteTeal, PaletteBlue, PaletteCyan, PalettePurple, PalettePink,
}

// playgroundFor makes the playground of a component page: its first
// example, when that is the component alone, with a choice for each
// variant key of its recipe that the component can pick and, if it takes
// one, its palette. The recipe is the one named after the page or, for a
// component built on another, such as a close button on the icon button,
// the one its root element is a part of. A component with no variants
// to pick gets choices from its shortcut methods instead, when the
// example's code calls that component and not a layout around it. A page whose
// first example offers no choice gets none.
func playgroundFor(component ComponentPage) (playground, bool) {
	if component.Playground.subject != nil {
		return component.Playground.playground()
	}
	if len(component.Examples) == 0 {
		return playground{}, false
	}
	first := component.Examples[0]
	source := sourceOf(first.Render)
	if strings.Contains(source, "return ") || strings.Contains(source, ":=") {
		return playground{}, false
	}
	rendered := first.Render()
	subject := reflect.ValueOf(rendered)
	result := playground{source: source, render: first.Render}
	recipe, found := RecipeByName(slug(component.Name))
	if !found {
		recipe, found = RecipeByName(rendered.Element().GetAttribute("data-scope"))
	}
	if found {
		for _, key := range recipe.Keys() {
			if axis, usable := variantAxis(first.Render, subject, recipe, key); usable {
				result.axes = append(result.axes, axis)
			}
		}
		if subject.MethodByName("PaletteBlue").IsValid() {
			axis := playgroundAxis{attribute: "data-palette", label: "Palette", unset: "from the page"}
			for _, palette := range palettes {
				axis.choices = append(axis.choices, playgroundChoice{value: string(palette), method: methodName("palette", string(palette))})
			}
			result.axes = append(result.axes, axis)
		}
	}
	if len(result.axes) == 0 && strings.HasPrefix(source, component.Name+"(") {
		result.axes = shortcutAxes(first.Render)
		if len(result.axes) > 0 {
			result.combinations = combinations(first.Render, result.axes)
		}
	}
	return result, len(result.axes) > 0
}

// introduction tells the reader what the playground's choices are.
func (play playground) introduction(name string) string {
	if len(play.combinations) > 0 {
		return "Pick its options: the " + name + " changes, and so does its code."
	}
	return "Pick a variant, a size or a palette: the " + name + " changes, and so does its code."
}

// variantAxis is the choice of one variant key: every value the
// component has a method for, found by name or by trying its methods,
// and the value it starts with, which needs no method. A key with fewer
// than two such values is no choice.
func variantAxis(render func() IsComponent, subject reflect.Value, recipe *Recipe, key VariantKey) (playgroundAxis, bool) {
	values := recipe.Values(key)
	if len(values) < 2 {
		return playgroundAxis{}, false
	}
	attribute := "data-" + string(key)
	chosen := subject.Interface().(IsComponent).Element().GetAttribute(attribute)
	if chosen == "" {
		chosen = recipe.Default(key)
	}
	axis := playgroundAxis{attribute: attribute, label: capitalised(string(key)), chosen: chosen, unset: "as written"}
	var tried map[string]string
	for _, value := range values {
		method := methodName(string(key), value)
		if !subject.MethodByName(method).IsValid() {
			if tried == nil {
				tried = choiceMethods(render, attribute)
			}
			method = tried[value]
		}
		if method == "" && value != chosen {
			continue
		}
		axis.choices = append(axis.choices, playgroundChoice{value: value, method: method})
	}
	return axis, len(axis.choices) > 1
}

// methodName is the shortcut method that sets a key to a value, as gomix
// shortcuts names it: size and "sm" make SizeSm, variant and "solid"
// VariantSolid.
func methodName(key string, value string) string {
	var name strings.Builder
	for _, word := range strings.FieldsFunc(key+" "+value, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}) {
		name.WriteString(capitalised(word))
	}
	return name.String()
}

// capitalised starts a word with a capital letter.
func capitalised(word string) string {
	if word == "" {
		return ""
	}
	return strings.ToUpper(word[:1]) + word[1:]
}
