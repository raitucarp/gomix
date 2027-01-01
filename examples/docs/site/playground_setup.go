package site

import (
	"reflect"
	"runtime"
	"strconv"
	"strings"
)

// PlaygroundSetup is a playground a component page sets up itself, for a
// component that needs more around it than its first example shows
// alone, or whose options take numbers: the subject, the frame it is
// shown in, and the choices of numbers it offers. Its shortcuts become
// choices too, as in any playground.
type PlaygroundSetup struct {
	// source is the code of the subject's function.
	source  string
	subject func() IsComponent
	frame   func(IsComponent) IsComponent
	axes    []playgroundAxis
}

// Play sets up a playground of what subject makes, shown inside what
// frame builds around it, such as the checkboxes an action bar counts;
// a nil frame shows the subject alone. Only the subject's code is shown
// beneath it, with the methods of the choices made.
func Play[Component IsComponent](subject func() Component, frame func(Component) IsComponent, choices ...PlaygroundNumbers[Component]) PlaygroundSetup {
	setup := PlaygroundSetup{subject: func() IsComponent { return subject() }}
	setup.frame = func(made IsComponent) IsComponent { return made }
	if frame != nil {
		setup.frame = func(made IsComponent) IsComponent { return frame(made.(Component)) }
	}
	setup.source = sourceNamed(functionName(subject))
	for _, choice := range choices {
		setup.axes = append(setup.axes, choice.axis)
	}
	return setup
}

// PlaygroundNumbers is a choice of numbers for one method of a
// component, made with Choose.
type PlaygroundNumbers[Component IsComponent] struct{ axis playgroundAxis }

// Choose offers the numbers a method that takes one can be called with,
// as a method expression such as (*BleedRootComponent).Inline, under a
// label. The playground starts with the method not called.
func Choose[Component IsComponent](label string, method func(Component, int) Component, numbers ...int) PlaygroundNumbers[Component] {
	name := methodNameOf(method)
	axis := playgroundAxis{attribute: "option-" + strings.ToLower(name), label: label, unset: SiteMessages.NotCalled()}
	for _, number := range numbers {
		written := strconv.Itoa(number)
		axis.choices = append(axis.choices, playgroundChoice{
			value:     written,
			method:    name,
			arguments: written,
			apply: func(subject reflect.Value) reflect.Value {
				return reflect.ValueOf(method(subject.Interface().(Component), number))
			},
		})
	}
	return PlaygroundNumbers[Component]{axis: axis}
}

// methodNameOf is the name of the method a method expression calls, such
// as Inline for (*RootComponent).Inline.
func methodNameOf(method any) string {
	full := runtime.FuncForPC(reflect.ValueOf(method).Pointer()).Name()
	full = strings.TrimSuffix(full, "-fm")
	return full[strings.LastIndex(full, ".")+1:]
}

// playground is the playground the setup makes: the choices of numbers,
// then the subject's shortcuts, every combination rendered ahead in its
// frame.
func (setup PlaygroundSetup) playground() (playground, bool) {
	axes := withinLimit(append(append([]playgroundAxis{}, setup.axes...), shortcutAxes(setup.subject)...))
	if len(axes) == 0 {
		return playground{}, false
	}
	result := playground{
		source: setup.source,
		render: func() IsComponent { return setup.frame(setup.subject()) },
		axes:   axes,
	}
	result.combinations = combinations(setup.subject, axes)
	for index := range result.combinations {
		result.combinations[index].component = setup.frame(result.combinations[index].component)
	}
	return result, true
}
