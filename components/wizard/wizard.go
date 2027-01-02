package wizard

import (
	"net/url"
	"slices"
	"strconv"

	"github.com/raitucarp/gomix/components/struct_form"
	"github.com/raitucarp/gomix/i18n"
)

// defaultName names a wizard's own inputs until Name changes it.
const defaultName = "wizard"

// RootComponent is a wizard: a struct form split into steps, followed
// by a review.
type RootComponent[Value any] struct {
	form     *struct_form.Form[Value]
	steps    []Step
	name     string
	current  int
	finished bool
	// language is empty until Read or Language gives one.
	language i18n.Language
}

// New splits form into steps. Fields no step asks for are carried along
// unseen.
func New[Value any](form *struct_form.Form[Value], steps ...Step) *RootComponent[Value] {
	return &RootComponent[Value]{form: form, steps: steps, name: defaultName}
}

// Name names the wizard's own inputs, the step and the pressed button, so
// they cannot meet a field of the struct; it is "wizard" unless set.
func (wizard *RootComponent[Value]) Name(name string) *RootComponent[Value] {
	wizard.name = name
	return wizard
}

// Language sets the language the wizard names steps in, in the words of
// the review's edit buttons. Read sets it too.
func (wizard *RootComponent[Value]) Language(language i18n.Language) *RootComponent[Value] {
	wizard.language = language
	return wizard
}

// Current returns the index of the step shown, counting from zero; the
// review is the index after the last step.
func (wizard *RootComponent[Value]) Current() int { return wizard.current }

// Reviewing reports whether the review is shown.
func (wizard *RootComponent[Value]) Reviewing() bool { return wizard.current == len(wizard.steps) }

// Finished reports whether the reader submitted from the review and every
// field passed its checks: the struct is ready to keep.
func (wizard *RootComponent[Value]) Finished() bool { return wizard.finished }

// Read takes a posted step: it fills the struct with every answer, then
// follows the button that was pressed. Next checks the step being left
// and stays on it with its errors when it fails; Submit checks every
// step and returns to the first that fails. Errors are said in language.
func (wizard *RootComponent[Value]) Read(values url.Values, language i18n.Language) *RootComponent[Value] {
	wizard.Language(language)
	wizard.form.Fill(values)
	current, err := strconv.Atoi(values.Get(wizard.name + suffixStep))
	if err != nil {
		current = 0
	}
	current = min(max(current, 0), len(wizard.steps))

	pressed := action(values.Get(wizard.name + suffixAction))
	switch {
	case pressed == actionBack:
		current = max(current-1, 0)
	case pressed == actionNext && current < len(wizard.steps):
		if errors := wizard.errorsOf(current); len(errors) > 0 {
			wizard.form.Errors(errors)
		} else {
			current++
		}
	case pressed == actionSubmit:
		current = wizard.submit()
	default:
		if index, isEdit := editedStep(pressed); isEdit {
			current = min(max(index, 0), len(wizard.steps))
		}
	}
	wizard.current = current
	return wizard
}

// submit checks every step and returns the step to show: the first that
// fails, or the review once the wizard is finished.
func (wizard *RootComponent[Value]) submit() int {
	for index := range wizard.steps {
		if errors := wizard.errorsOf(index); len(errors) > 0 {
			wizard.form.Errors(errors)
			return index
		}
	}
	wizard.finished = true
	return len(wizard.steps)
}

// errorsOf checks the struct and keeps the errors of one step's fields.
func (wizard *RootComponent[Value]) errorsOf(index int) struct_form.FieldErrors {
	names := wizard.namesOf(index)
	errors := struct_form.FieldErrors{}
	for name, phrase := range wizard.form.Check(wizard.language) {
		if slices.Contains(names, name) {
			errors[name] = phrase
		}
	}
	return errors
}

// namesOf returns the submitted names of one step's fields.
func (wizard *RootComponent[Value]) namesOf(index int) []string {
	var names []string
	for _, field := range wizard.steps[index].fields {
		names = append(names, wizard.form.NameOf(field))
	}
	return names
}
