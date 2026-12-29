package steps

import (
	"strconv"

	"golang.org/x/net/html"
)

// RootComponent is a set of steps: the list of steps and, optionally, a
// panel per step and the triggers that move between them.
type RootComponent struct {
	element *HtmlElement
	list    *ListComponent
	options stepsOptions
}

// Root renders steps: the list, then children such as each step's Content,
// a CompletedContent and the PrevTrigger and NextTrigger, which may sit in
// any layout. The first step is current until DefaultStep chooses another.
func Root(list *ListComponent, children ...IsComponent) *RootComponent {
	element := Div(list.element).Element()
	recipe.Part(element, RootPart)
	Controllable(element, "step")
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
	eachPart(steps.element.GetNode(), func(part *HtmlElement, name string) {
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
	AttachData(steps.element, stepsData, steps.options)
}

// eachPart calls visit with every part of these steps below node, leaving
// out steps nested inside them.
func eachPart(node *html.Node, visit func(part *HtmlElement, name string)) {
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		part := CreateElementByNode(child)
		if child.Type != html.ElementNode {
			continue
		}
		name := part.GetAttribute("data-part")
		if part.GetAttribute("data-scope") == "steps" {
			if name == RootPart {
				continue
			}
			visit(part, name)
		}
		eachPart(child, visit)
	}
}

// markState marks a part of step index as complete, current or still to
// come; the current step's trigger also gets aria-current.
func markState(part *HtmlElement, index int, current int) {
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
func setFlag(part *HtmlElement, key string, on bool) {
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
		AttachBinding(trigger, triggerBinding)
	}
	return steps
}

// Vertical stacks the steps in a column.
func (steps *RootComponent) Vertical() *RootComponent {
	recipe.Set(steps.element, KeyOrientation, string(OrientationVertical))
	return steps
}

// Variant sets the look of the step indicators.
func (steps *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(steps.element, KeyVariant, string(variant))
	return steps
}

// Size sets the steps' size.
func (steps *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(steps.element, KeySize, string(size))
	return steps
}

// Palette sets the colours of the completed and current steps.
func (steps *RootComponent) Palette(palette Palette) *RootComponent {
	SetPalette(steps.element, palette)
	return steps
}

// Element returns the steps' element.
func (steps *RootComponent) Element() *HtmlElement { return steps.element }

// Component returns the steps for utility styles.
func (steps *RootComponent) Component() *Comp { return &Comp{El: steps.element} }
