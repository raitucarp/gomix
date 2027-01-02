package wizard

import (
	"strconv"
	"strings"
)

// action is what the pressed button asks for. Only the pressed submit
// button sends its value, so the value says which one it was.
type action string

// The buttons of a wizard.
const (
	actionBack   action = "back"
	actionNext   action = "next"
	actionSubmit action = "submit"
	// actionEdit starts the value of a review's button that returns to a
	// step, followed by the step's index.
	actionEdit action = "edit-"
)

// editStep is the action of returning to the step at index.
func editStep(index int) action {
	return actionEdit + action(strconv.Itoa(index))
}

// editedStep reads the index of an edit action, and whether it is one.
func editedStep(pressed action) (int, bool) {
	text, isEdit := strings.CutPrefix(string(pressed), string(actionEdit))
	if !isEdit {
		return 0, false
	}
	index, err := strconv.Atoi(text)
	return index, err == nil
}

// The names of the wizard's own inputs, after the form's name.
const (
	suffixStep   = "-step"
	suffixAction = "-action"
)
