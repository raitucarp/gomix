package tour

import (
	"strconv"

	"github.com/raitucarp/gomix/i18n"
)

// StepComponent is one step of a tour: a dialog next to its target.
type StepComponent struct {
	target      string
	placement   Placement
	element     *HtmlElement
	title       *TitleComponent
	description *DescriptionComponent
	control     *HtmlElement
}

// Step renders a step pointing at the element target selects, such as
// "#search"; an empty target centres the step on the page. Its children
// are usually a Title and a Description.
func Step(target string, children ...IsComponent) *StepComponent {
	element := Div().Element()
	recipe.Part(element, partContent)
	element.AddAttribute("popover", "manual")
	element.Role("dialog")
	element.AddAttribute("tabindex", "-1")
	contentBinding.Bind(element)

	closeButton := Button(GlyphRender(GlyphClose)).Element()
	recipe.Part(closeButton, partCloseTrigger)
	closeButton.AddAttribute("type", "button")
	closeButton.AriaTranslation("label", Messages.SkipTour())
	closeBinding.Bind(closeButton)
	element.Children(closeButton)

	step := &StepComponent{target: target, placement: PlacementBottom, element: element}
	for _, child := range children {
		switch part := child.(type) {
		case *TitleComponent:
			step.title = part
		case *DescriptionComponent:
			step.description = part
		}
		element.Children(child.Element())
	}
	return step
}

// number adds the step's progress text and buttons, which depend on its
// place in the tour: Back from the second step on, and Finish on the
// last.
func (step *StepComponent) number(index int, count int) {
	step.element.AddAttribute("data-index", strconv.Itoa(index))
	progress := Span(Translation(Messages.StepOf(index+1, count))).Element()
	recipe.Part(progress, partProgressText)

	actions := Div().Element()
	recipe.Part(actions, partActions)
	if index > 0 {
		actions.Children(newAction(Messages.Back(), previousBinding, "secondary"))
	}
	if index < count-1 {
		actions.Children(newAction(Messages.Next(), nextBinding, "primary"))
	} else {
		actions.Children(newAction(Messages.Finish(), nextBinding, "primary"))
	}
	step.control = Div(progress, actions).Element()
	recipe.Part(step.control, partControl)
	step.element.Children(step.control)
}

// newAction renders a step button; importance is "primary" or
// "secondary".
func newAction(label i18n.Phrase, binding ScriptBinding, importance string) *HtmlElement {
	element := Button(Translation(label)).Element()
	recipe.Part(element, partActionTrigger)
	element.AddAttribute("type", "button")
	element.AddAttribute("data-importance", importance)
	binding.Bind(element)
	return element
}

// identify labels the step's dialog with its title and description.
func (step *StepComponent) identify(id string) {
	if step.title != nil {
		step.title.element.AddAttribute("id", id+"-title")
		step.element.Aria("labelledby", id+"-title")
	}
	if step.description != nil {
		step.description.element.AddAttribute("id", id+"-description")
		step.element.Aria("describedby", id+"-description")
	}
}

// Placement sets the side of the target the step sits on; below it by
// default. The step moves to stay within the window.
func (step *StepComponent) Placement(placement Placement) *StepComponent {
	step.placement = placement
	step.element.AddAttribute("data-placement", string(placement))
	return step
}

// Element returns the step's element.
func (step *StepComponent) Element() *HtmlElement { return step.element }
