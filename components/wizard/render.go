package wizard

import (
	"strconv"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/button"
	"github.com/raitucarp/gomix/components/fieldset"
	"github.com/raitucarp/gomix/components/form"
	"github.com/raitucarp/gomix/components/heading"
	"github.com/raitucarp/gomix/components/internal/messages"
	"github.com/raitucarp/gomix/components/steps"
	"github.com/raitucarp/gomix/components/struct_form"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// Render renders the current step, or the review, as a form: the
// progress through the steps, the step's fields in a fieldset named by
// its title, the answers of the other steps as hidden inputs, and the
// buttons.
func (wizard *RootComponent[Value]) Render() *form.RootComponent {
	root := element.Div(wizard.progress()).Element()
	recipe.Part(root, ui.RootPart)
	// Enter presses the first submit button; make it the one going on.
	root.Children(wizard.defaultButton())
	if wizard.Reviewing() {
		root.Children(wizard.review())
	} else {
		root.Children(wizard.step())
	}
	root.Children(
		element.Input().Type(element.HiddenInputType).Name(wizard.name+suffixStep).Value(strconv.Itoa(wizard.current)).Element(),
		wizard.actions(),
	)
	return wizard.form.Wrap(root)
}

// progress renders the steps with the current one marked, the review
// last.
func (wizard *RootComponent[Value]) progress() *steps.RootComponent {
	var items []*steps.ItemComponent
	for _, step := range wizard.steps {
		items = append(items, steps.Item(steps.Title(step.title())))
	}
	items = append(items, steps.Item(steps.Title(element.Translation(messages.Messages.Review()))))
	return steps.Root(steps.List(items...)).DefaultStep(wizard.current)
}

// step renders the current step's fields in a fieldset whose legend is
// the step's title and place.
func (wizard *RootComponent[Value]) step() *fieldset.RootComponent {
	step := wizard.steps[wizard.current]
	count := element.Span(element.Translation(messages.Messages.StepOf(wizard.current+1, len(wizard.steps)))).Element()
	recipe.Part(count, partCount)
	return fieldset.Root(
		fieldset.Legend(count, step.title()),
		fieldset.Content(wizard.form.Show(step.fields...).Fields()),
	)
}

// review renders every step's answers under its title, each with a
// button back to the step, and carries every answer as hidden inputs.
func (wizard *RootComponent[Value]) review() *element.HtmlElement {
	review := element.Div(heading.Root(element.Translation(messages.Messages.Review()))).Element()
	recipe.Part(review, partReview)
	for index, step := range wizard.steps {
		edit := wizard.button(element.Translation(messages.Messages.EditStep(step.titleIn(wizard.language))), editStep(index), true).VariantOutline().SizeSm()
		section := element.Section(
			heading.Root(step.title()).As(heading.Level3).Size(heading.SizeMd),
			wizard.form.Show(step.fields...).Summary(),
			edit,
		).Element()
		recipe.Part(section, partSection)
		review.Children(section)
	}
	review.Children(wizard.form.Show().HiddenFields())
	return review
}

// actions renders the buttons: back, then next, review or submit.
func (wizard *RootComponent[Value]) actions() *element.HtmlElement {
	var buttons []components.IsComponent
	if wizard.current > 0 {
		buttons = append(buttons, wizard.button(element.Translation(messages.Messages.Back()), actionBack, true).VariantOutline())
	}
	buttons = append(buttons, wizard.forward(false))
	return struct_form.Actions(buttons...)
}

// forward renders the button going on: next, review on the last step, or
// submit on the review.
func (wizard *RootComponent[Value]) forward(hidden bool) *button.RootComponent {
	label, pressed := messages.Messages.Next(), actionNext
	switch {
	case wizard.Reviewing():
		label, pressed = messages.Messages.Submit(), actionSubmit
	case wizard.current == len(wizard.steps)-1:
		label = messages.Messages.Review()
	}
	forward := wizard.button(element.Translation(label), pressed, false)
	if hidden {
		recipe.Part(forward.Element(), partDefault)
		forward.Element().AddAttribute("tabindex", "-1")
		forward.Element().AriaHidden(true)
	}
	return forward
}

// defaultButton is a copy of the forward button, first in the form and
// seen by no one, so Enter goes on instead of back.
func (wizard *RootComponent[Value]) defaultButton() *element.HtmlElement {
	return wizard.forward(true).Element()
}

// button renders a submit button sending pressed. One that leaves the
// step without finishing it skips the browser's checks.
func (wizard *RootComponent[Value]) button(label components.IsComponent, pressed action, skipChecks bool) *button.RootComponent {
	rendered := button.Root(label).Type(button.TypeSubmit).Name(wizard.name + suffixAction).Value(string(pressed))
	if skipChecks {
		rendered.Element().AddAttributeBool("formnovalidate")
	}
	return rendered
}
