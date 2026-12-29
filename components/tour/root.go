package tour

import (
	"hash/fnv"
	"strconv"
	"strings"
)

// RootComponent is a tour: its steps and the spotlight, which stay hidden
// until the tour starts.
type RootComponent struct {
	element *HtmlElement
	steps   []*StepComponent
	options tourOptions
}

// Root renders a tour of steps, in order. Start it with a Trigger, or with
// AutoStart.
func Root(steps ...*StepComponent) *RootComponent {
	spotlight := Div().Element()
	recipe.Part(spotlight, partSpotlight)
	spotlight.AddAttribute("popover", "manual")
	spotlight.Aria("hidden", "true")

	element := Div(spotlight).Element()
	recipe.Part(element, RootPart)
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
	AttachData(tour.element, tourData, tour.options)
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
func (tour *RootComponent) ID(id string) *RootComponent {
	tour.identify(id)
	return tour
}

// Size sets how wide the steps are.
func (tour *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(tour.element, KeySize, string(size))
	return tour
}

// Palette sets the colours of the step buttons and the focus ring.
func (tour *RootComponent) Palette(palette Palette) *RootComponent {
	SetPalette(tour.element, palette)
	return tour
}

// Element returns the tour's element.
func (tour *RootComponent) Element() *HtmlElement { return tour.element }

// Component returns the tour for utility styles.
func (tour *RootComponent) Component() *Comp { return &Comp{El: tour.element} }
