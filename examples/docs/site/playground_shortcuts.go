package site

import (
	"reflect"
	"sort"
	"strings"
	"unicode"
)

// combinationLimit caps how many versions of a component a shortcut
// playground renders; axes past it are left out.
const combinationLimit = 64

// playgroundCombination is the component as one set of choices makes it,
// rendered ahead, since a shortcut can change more than an attribute.
type playgroundCombination struct {
	// key is the value of every axis, in order, joined by
	// combinationSeparator.
	key       string
	component IsComponent
}

const combinationSeparator = "|"

// shortcutAxes finds the choices of a component that has no recipe
// variants, from its shortcut methods: the methods that take nothing and
// return the component. Shortcuts named after one of its options, such
// as RatioWide and RatioSquare after Ratio, make one axis; any other
// shortcut that changes the component, such as Attached, is an axis of
// its own that turns it on. Shortcuts that change nothing visible are
// left out, and of two that make the same component the one with the
// longer, fuller name stays.
func shortcutAxes(render func() IsComponent) []playgroundAxis {
	subjectType := reflect.TypeOf(render())
	steady := render().Element().Render() == render().Element().Render()
	if !steady {
		return nil
	}
	baseline := render().Element().Render()
	options := map[string]bool{}
	var shortcuts []string
	for index := 0; index < subjectType.NumMethod(); index++ {
		method := subjectType.Method(index)
		if method.Type.NumOut() != 1 || method.Type.Out(0) != subjectType {
			continue
		}
		switch method.Type.NumIn() {
		case 1:
			shortcuts = append(shortcuts, method.Name)
		case 2:
			options[method.Name] = true
		}
	}
	grouped := map[string][]string{}
	var toggles []string
	for _, name := range shortcuts {
		if option := optionOf(name, options); option != "" {
			grouped[option] = append(grouped[option], name)
		} else {
			toggles = append(toggles, name)
		}
	}
	var axes []playgroundAxis
	var names []string
	for option := range grouped {
		names = append(names, option)
	}
	sort.Strings(names)
	for _, option := range names {
		if axis, usable := optionAxis(render, baseline, option, grouped[option]); usable {
			axes = append(axes, axis)
		}
	}
	sort.Strings(toggles)
	for _, name := range toggles {
		if rendered, works := renderedWith(render, name); works && rendered != baseline {
			axes = append(axes, playgroundAxis{
				attribute: "option-" + strings.ToLower(name),
				label:     strings.Join(words(name), " "),
				chosen:    "off",
				choices:   []playgroundChoice{{value: "off"}, {value: "on", method: name}},
			})
		}
	}
	return withinLimit(axes)
}

// optionAxis is the axis of one option's shortcuts. The shortcut that
// leaves the component as it is names the value it starts with; when
// none does, it starts as written, with no shortcut.
func optionAxis(render func() IsComponent, baseline string, option string, shortcuts []string) (playgroundAxis, bool) {
	sort.Slice(shortcuts, func(i, j int) bool { return len(shortcuts[i]) > len(shortcuts[j]) })
	axis := playgroundAxis{attribute: "option-" + strings.ToLower(option), label: strings.Join(words(option), " "), unset: SiteMessages.AsWritten()}
	seen := map[string]bool{}
	for _, name := range shortcuts {
		rendered, works := renderedWith(render, name)
		if !works || seen[rendered] {
			continue
		}
		seen[rendered] = true
		value := strings.Join(words(strings.TrimPrefix(name, option)), " ")
		axis.choices = append(axis.choices, playgroundChoice{value: value, method: name})
		if rendered == baseline {
			axis.chosen = value
		}
	}
	sort.Slice(axis.choices, func(i, j int) bool { return axis.choices[i].method < axis.choices[j].method })
	if axis.chosen != "" {
		for index := range axis.choices {
			if axis.choices[index].value == axis.chosen {
				axis.choices[index].method = ""
			}
		}
	}
	return axis, len(axis.choices) > 1 || (len(axis.choices) == 1 && axis.chosen == "")
}

// withinLimit keeps the first axes whose combinations fit under
// combinationLimit.
func withinLimit(axes []playgroundAxis) []playgroundAxis {
	count := 1
	for index, axis := range axes {
		size := len(axis.choices)
		if axis.chosen == "" {
			size++
		}
		if count*size > combinationLimit {
			return axes[:index]
		}
		count *= size
	}
	return axes
}

// combinations renders the component once for every set of choices, an
// axis that starts as written offering that as a choice too.
func combinations(render func() IsComponent, axes []playgroundAxis) []playgroundCombination {
	choicesOf := make([][]playgroundChoice, len(axes))
	for index, axis := range axes {
		choicesOf[index] = axis.choices
		if axis.chosen == "" {
			choicesOf[index] = append([]playgroundChoice{{}}, axis.choices...)
		}
	}
	var result []playgroundCombination
	picked := make([]playgroundChoice, len(axes))
	var walk func(depth int)
	walk = func(depth int) {
		if depth == len(axes) {
			result = append(result, combined(render, picked))
			return
		}
		for _, choice := range choicesOf[depth] {
			picked[depth] = choice
			walk(depth + 1)
		}
	}
	walk(0)
	return result
}

// combined renders the component with the methods of the picked choices
// called in turn.
func combined(render func() IsComponent, picked []playgroundChoice) playgroundCombination {
	keys := make([]string, len(picked))
	subject := reflect.ValueOf(render())
	for index, choice := range picked {
		keys[index] = choice.value
		if choice.apply != nil {
			subject = choice.apply(subject)
		} else if choice.method != "" {
			subject = subject.MethodByName(choice.method).Call(nil)[0]
		}
	}
	return playgroundCombination{key: strings.Join(keys, combinationSeparator), component: subject.Interface().(IsComponent)}
}

// optionOf is the longest option name that starts a shortcut's name, as
// Ratio starts RatioWide; "" when none does.
func optionOf(shortcut string, options map[string]bool) string {
	found := ""
	for option := range options {
		if len(option) < len(shortcut) && strings.HasPrefix(shortcut, option) && len(option) > len(found) {
			next := rune(shortcut[len(option)])
			if unicode.IsUpper(next) || unicode.IsDigit(next) {
				found = option
			}
		}
	}
	return found
}

// renderedWith renders the component with one shortcut called, and says
// whether the call worked.
func renderedWith(render func() IsComponent, name string) (rendered string, works bool) {
	defer func() {
		if recover() != nil {
			rendered, works = "", false
		}
	}()
	called := reflect.ValueOf(render()).MethodByName(name).Call(nil)[0].Interface()
	component, isComponent := called.(IsComponent)
	if !isComponent {
		return "", false
	}
	return component.Element().Render(), true
}

// words splits a Go name into lower-case words: "SlideFromTop" makes
// slide, from and top.
func words(name string) []string {
	var result []string
	var current []rune
	for index, letter := range name {
		startsWord := unicode.IsUpper(letter) && index > 0
		if startsWord && len(current) > 0 {
			result = append(result, strings.ToLower(string(current)))
			current = nil
		}
		current = append(current, letter)
	}
	if len(current) > 0 {
		result = append(result, strings.ToLower(string(current)))
	}
	return result
}
