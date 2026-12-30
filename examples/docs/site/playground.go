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
	// from the page, as a palette does.
	chosen string
}

// playgroundChoice is one value of an axis and the method that picks it.
type playgroundChoice struct {
	value  string
	method string
}

// palettes are the colour scales a playground offers.
var palettes = []Palette{
	PaletteGray, PaletteRed, PaletteOrange, PaletteYellow, PaletteGreen,
	PaletteTeal, PaletteBlue, PaletteCyan, PalettePurple, PalettePink,
}

// playgroundFor makes the playground of a component page: its first
// example, when that is the component alone, with a choice for each
// variant key of its recipe and, if it takes one, its palette. A page
// whose first example cannot take the choices gets none.
func playgroundFor(component ComponentPage) (playground, bool) {
	recipe, found := RecipeByName(slug(component.Name))
	if !found || len(component.Examples) == 0 {
		return playground{}, false
	}
	first := component.Examples[0]
	source := sourceOf(first.Render)
	if strings.Contains(source, "return ") || strings.Contains(source, ":=") {
		return playground{}, false
	}
	subject := reflect.ValueOf(first.Render())
	result := playground{source: source, render: first.Render}
	for _, key := range recipe.Keys() {
		values := recipe.Values(key)
		if len(values) < 2 {
			continue
		}
		axis := playgroundAxis{attribute: "data-" + string(key), label: capitalised(string(key)), chosen: recipe.Default(key)}
		for _, value := range values {
			method := methodName(string(key), value)
			if !subject.MethodByName(method).IsValid() {
				return playground{}, false
			}
			axis.choices = append(axis.choices, playgroundChoice{value: value, method: method})
		}
		result.axes = append(result.axes, axis)
	}
	if subject.MethodByName("PaletteBlue").IsValid() {
		axis := playgroundAxis{attribute: "data-palette", label: "Palette"}
		for _, palette := range palettes {
			axis.choices = append(axis.choices, playgroundChoice{value: string(palette), method: methodName("palette", string(palette))})
		}
		result.axes = append(result.axes, axis)
	}
	return result, len(result.axes) > 0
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
