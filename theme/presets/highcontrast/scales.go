package highcontrast

import (
	"fmt"
	"slices"
)

// grays are the neutral scales: their surfaces turn white (black in dark
// mode) and their borders, fills and text black (white in dark mode).
var grays = []string{"gray", "mauve", "slate", "sage", "olive", "sand"}

// colours are the chromatic scales: their borders and text take the
// darkest step (the lightest in dark mode), and their solid fills too,
// except for the bright scales, whose fills carry dark text already.
var colours = []string{
	"tomato", "red", "ruby", "crimson", "pink", "plum", "purple", "violet", "iris", "indigo",
	"blue", "cyan", "teal", "jade", "green", "grass", "brown", "bronze", "gold", "sky",
	"mint", "lime", "yellow", "amber", "orange",
}

// brightColours are the scales whose solid fills hold dark text.
var brightColours = []string{"sky", "mint", "lime", "yellow", "amber"}

// The theme keys of a scale's steps, by role: Radix steps 1-2 are
// backgrounds, 6-8 borders, 9-10 solid fills and 11-12 text.
var (
	backgroundKeys = []int{25, 50}
	borderKeys     = []int{400, 500, 600}
	fillKeys       = []int{700, 800}
	textKeys       = []int{900}
)

// change sets one colour variable.
type change struct {
	key   string
	value string
}

// reference is the value of another colour variable.
func reference(key string) string { return "var(--color-" + key + ")" }

// changes returns every variable the preset sets.
func changes() []change {
	var list []change
	set := func(scale string, keys []int, value string) {
		for _, key := range keys {
			list = append(list, change{key: fmt.Sprintf("%s-%d", scale, key), value: value})
		}
	}
	for _, gray := range grays {
		set(gray, backgroundKeys, reference("white"))
		set(gray, slices.Concat(borderKeys, fillKeys, textKeys, []int{950}), reference("black"))
		set(gray+"-dark", backgroundKeys, reference("black"))
		set(gray+"-dark", slices.Concat(borderKeys, fillKeys, textKeys, []int{950}), reference("white"))
	}
	for _, colour := range colours {
		darkest := reference(colour + "-950")
		lightest := reference(colour + "-dark-950")
		set(colour, slices.Concat(borderKeys, textKeys), darkest)
		set(colour+"-dark", slices.Concat(borderKeys, textKeys), lightest)
		if !slices.Contains(brightColours, colour) {
			set(colour, fillKeys, darkest)
		}
	}
	return list
}
