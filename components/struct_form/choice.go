package struct_form

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/i18n"
)

// Choice is one choice of a select: the value it submits and the words it
// shows.
type Choice struct {
	value string
	// label builds the words anew for each place they are shown.
	label func() components.IsComponent
}

// ChoiceText offers value, shown as text.
func ChoiceText(value, text string) Choice {
	return Choice{value: value, label: func() components.IsComponent { return element.Text(text) }}
}

// ChoiceTranslation offers value, shown as a phrase said in the page's
// language.
func ChoiceTranslation(value string, phrase i18n.Phrase) Choice {
	return Choice{value: value, label: func() components.IsComponent { return element.Translation(phrase) }}
}
