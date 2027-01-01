package tour

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"hash/fnv"
	"strconv"
	"strings"
)

// RootComponent is a tour: its steps and the spotlight, which stay hidden
// until the tour starts.
type RootComponent struct {
	element *element.HtmlElement
	steps   []*StepComponent
	options tourOptions
}

// Root renders a tour of steps, in order. Start it with a Trigger, or with
// AutoStart.
func Root(steps ...*StepComponent) *RootComponent {
	spotlight := element.Div().Element()
	recipe.Part(spotlight, partSpotlight)
	spotlight.AddAttribute("popover", "manual")
	spotlight.Aria("hidden", "true")

	element := element.Div(spotlight).Element()
	recipe.Part(element, ui.RootPart)
	tour := &RootComponent{element: element, steps: steps}
	for index, step := range steps {
		step.number(index, len(steps))
		element.Children(step.element)
		tour.options.Steps = append(tour.options.Steps, stepOptions{Target: step.target, Placement: step.placement})
	}
	tour.identify(baseID(steps))
	tour.update()
	return tour
}

// baseID names the tour's elements. It is derived from the step targets,
// so it is stable across renders.
func baseID(steps []*StepComponent) string {
	targets := make([]string, len(steps))
	for index, step := range steps {
		targets[index] = step.target
	}
	hash := fnv.New32a()
	hash.Write([]byte(strings.Join(targets, "\x00")))
	return "gomix-tour-" + strconv.FormatUint(uint64(hash.Sum32()), 36)
}

// identify names the root, which triggers address, and links each step to
// its title and description.
func (tour *RootComponent) identify(base string) {
	tour.element.AddAttribute("id", base)
	for index, step := range tour.steps {
		step.identify(base + "-step-" + strconv.Itoa(index))
	}
}

// update renders the behaviour's options.
func (tour *RootComponent) update() {
	tourData.Attach(tour.element, tour.options)
}

// StorageKey keeps the reader's progress in the browser's local storage
// under key: a finished or skipped tour does not start by itself again,
// and an interrupted one resumes at its step.
func (tour *RootComponent) StorageKey(key string) *RootComponent {
	tour.options.StorageKey = key
	tour.update()
	return tour
}

// AutoStart starts the tour when the page loads, unless the reader has
// finished it before (see StorageKey).
func (tour *RootComponent) AutoStart() *RootComponent {
	tour.options.AutoStart = true
	tour.update()
	return tour
}

// ID names the tour's root, which a Trigger addresses. Set it when two
// tours on one page have the same targets.
func (tour *RootComponent) Id(id element.ElementIdentifier) *RootComponent {
	tour.identify(string(string(id)))
	return tour
}

// Size sets how wide the steps are.
func (tour *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(tour.element, ui.KeySize, string(size))
	return tour
}

// Palette sets the colours of the step buttons and the focus ring.
func (tour *RootComponent) Palette(palette ui.Palette) *RootComponent {
	ui.SetPalette(tour.element, palette)
	return tour
}

// Element returns the tour's element.
func (tour *RootComponent) Element() *element.HtmlElement { return tour.element }

// Component returns the tour for utility styles.
func (tour *RootComponent) Component() *components.Comp { return &components.Comp{El: tour.element} }
