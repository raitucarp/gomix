package site

import (
	"reflect"
	"strings"
	"testing"
)

// A value whose shortcut is not named key plus value is found by what the
// shortcut does: Image's "1/1" is AspectRatioSquare.
func TestChoiceMethodsFindShortcutsByEffect(t *testing.T) {
	render := func() IsComponent { return Image("/harbour.jpg", "The harbour") }
	methods := choiceMethods(render, "data-aspect-ratio")
	if methods["1/1"] != "AspectRatioSquare" {
		t.Errorf(`"1/1" picked by %q, want AspectRatioSquare (all: %v)`, methods["1/1"], methods)
	}
}

// Every value of Image's aspect ratio becomes a choice, so the key is an
// axis although no method is named AspectRatio11.
func TestVariantAxisUsesFoundShortcuts(t *testing.T) {
	render := func() IsComponent { return Image("/harbour.jpg", "The harbour") }
	recipe, found := RecipeByName("image")
	if !found {
		t.Fatal("no image recipe")
	}
	axis, usable := variantAxis(render, reflect.ValueOf(render()), recipe, "aspect-ratio")
	if !usable {
		t.Fatal("aspect ratio is no axis")
	}
	if len(axis.choices) != len(recipe.Values("aspect-ratio")) {
		t.Errorf("%d choices, want one for each of %v", len(axis.choices), recipe.Values("aspect-ratio"))
	}
}

// AspectRatio has no variants: its Ratio shortcuts make one axis. Its
// default ratio comes from its recipe, so no shortcut leaves it as it is
// and the axis starts as written; every version is rendered ahead.
func TestShortcutAxesGroupAnOptionsShortcuts(t *testing.T) {
	render := func() IsComponent { return AspectRatio(Text("Map")) }
	axes := shortcutAxes(render)
	var ratio *playgroundAxis
	for index := range axes {
		if axes[index].label == "ratio" {
			ratio = &axes[index]
		}
	}
	if ratio == nil {
		t.Fatalf("no ratio axis in %+v", axes)
	}
	if ratio.chosen != "" || ratio.unset.String() != SiteMessages.AsWritten().String() {
		t.Errorf("ratio starts at %q (%q), want as written", ratio.chosen, ratio.unset)
	}
	values := map[string]string{}
	for _, choice := range ratio.choices {
		values[choice.value] = choice.method
	}
	if values["wide"] != "RatioWide" || values["square"] != "RatioSquare" {
		t.Errorf("choices %v", values)
	}
	versions := combinations(render, axes)
	if len(versions) != len(ratio.choices)+1 {
		t.Errorf("%d versions for %d ratios", len(versions), len(ratio.choices))
	}
}

// A shortcut that belongs to no option, such as Group's Attached, turns
// the component on or off.
func TestShortcutAxesToggle(t *testing.T) {
	render := func() IsComponent { return Group(Text("One"), Text("Two")) }
	for _, axis := range shortcutAxes(render) {
		if axis.label == "attached" {
			if axis.chosen != "off" || axis.choices[1].method != "Attached" {
				t.Errorf("attached axis %+v", axis)
			}
			return
		}
	}
	t.Error("no attached axis")
}

func TestWords(t *testing.T) {
	if got := strings.Join(words("SlideFromTop"), " "); got != "slide from top" {
		t.Errorf("words = %q", got)
	}
}
