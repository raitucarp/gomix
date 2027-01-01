package steps

import (
	"strconv"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"golang.org/x/net/html"
)

// RootComponent is a set of steps: the list of steps and, optionally, a
// panel per step and the triggers that move between them.
type RootComponent struct {
	element *element.HtmlElement
	list    *ListComponent
	options stepsOptions
}

// Root renders steps: the list, then children such as each step's Content,
// a CompletedContent and the PrevTrigger and NextTrigger, which may sit in
// any layout. The first step is current until DefaultStep chooses another.
func Root(list *ListComponent, children ...components.IsComponent) *RootComponent {
	element := element.Div(list.element).Element()
	recipe.Part(element, ui.RootPart)
	behavior.Controllable(element, "step")
	for _, child := range children {
		element.Children(child.Element())
	}
	steps := &RootComponent{element: element, list: list, options: stepsOptions{Count: len(list.items)}}
	steps.update()
	return steps
}

// update renders the state of every step and the behaviour's options, so
// the page is right before any script runs.
func (steps *RootComponent) update() {
	current, count := steps.options.Step, steps.options.Count
	eachPart(steps.element.GetNode(), func(part *element.HtmlElement, name string) {
		index, err := strconv.Atoi(part.GetAttribute("data-index"))
		indexed := err == nil
		switch name {
		case partItem, partTrigger, partIndicator, partSeparator:
			if indexed {
				markState(part, index, current)
			}
		case partContent:
			setFlag(part, "hidden", !indexed || index != current)
		case partCompletedContent:
			setFlag(part, "hidden", current < count)
		case partPrevTrigger:
			setFlag(part, "disabled", current <= 0)
		case partNextTrigger:
			setFlag(part, "disabled", current >= count)
		}
	})
	stepsData.Attach(steps.element, steps.options)
}

// eachPart calls visit with every part of these steps below node, leaving
// out steps nested inside them.
func eachPart(node *html.Node, visit func(part *element.HtmlElement, name string)) {
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		part := element.CreateElementByNode(child)
		if child.Type != html.ElementNode {
			continue
		}
		name := part.GetAttribute("data-part")
		if part.GetAttribute("data-scope") == "steps" {
			if name == ui.RootPart {
				continue
			}
			visit(part, name)
		}
		eachPart(child, visit)
	}
}

// markState marks a part of step index as complete, current or still to
// come; the current step's trigger also gets aria-current.
func markState(part *element.HtmlElement, index int, current int) {
	setFlag(part, "data-complete", index < current)
	setFlag(part, "data-current", index == current)
	setFlag(part, "data-incomplete", index > current)
	if part.GetAttribute("data-part") == partTrigger {
		if index == current {
			part.Aria("current", "step")
		} else {
			part.RemoveAttribute("aria-current")
		}
	}
}

// setFlag adds or removes a boolean attribute.
func setFlag(part *element.HtmlElement, key string, on bool) {
	if on {
		part.AddAttributeBool(key)
	} else {
		part.RemoveAttribute(key)
	}
}

// DefaultStep makes the step at index current when the page loads,
// counting from zero; the steps before it are complete. An index equal to
// the number of steps completes them all and shows the CompletedContent.
func (steps *RootComponent) DefaultStep(index int) *RootComponent {
	steps.options.Step = max(0, min(index, steps.options.Count))
	steps.update()
	return steps
}

// Clickable lets the reader go to any step by pressing it: each step's
// indicator and title become a button.
func (steps *RootComponent) Clickable() *RootComponent {
	for _, item := range steps.list.items {
		trigger := item.trigger
		trigger.ChangeTagName("button")
		trigger.AddAttribute("type", "button")
		triggerBinding.Bind(trigger)
	}
	return steps
}

// Vertical stacks the steps in a column.
func (steps *RootComponent) Vertical() *RootComponent {
	recipe.Set(steps.element, ui.KeyOrientation, string(ui.OrientationVertical))
	return steps
}

// Variant sets the look of the step indicators.
func (steps *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(steps.element, ui.KeyVariant, string(variant))
	return steps
}

// Size sets the steps' size.
func (steps *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(steps.element, ui.KeySize, string(size))
	return steps
}

// Palette sets the colours of the completed and current steps.
func (steps *RootComponent) Palette(palette ui.Palette) *RootComponent {
	ui.SetPalette(steps.element, palette)
	return steps
}

// Element returns the steps' element.
func (steps *RootComponent) Element() *element.HtmlElement { return steps.element }

// Component returns the steps for utility styles.
func (steps *RootComponent) Component() *components.Comp { return &components.Comp{El: steps.element} }
