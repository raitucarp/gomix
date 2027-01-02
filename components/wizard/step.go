package wizard

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/i18n"
)

// Step is one step of a wizard: its title and the fields it asks for.
type Step struct {
	// title builds the title anew for each place it is shown.
	title func() components.IsComponent
	// titleIn is the title in a language, for the words that name it.
	titleIn func(language i18n.Language) string
	fields  []any
}

// StepText is a step titled with text, asking for fields: pointers to
// fields of the struct the wizard's form was built for.
func StepText(title string, fields ...any) Step {
	return Step{
		title:   func() components.IsComponent { return element.Text(title) },
		titleIn: func(i18n.Language) string { return title },
		fields:  fields,
	}
}

// StepTranslation is a step titled with a phrase said in the page's
// language, asking for fields: pointers to fields of the struct the
// wizard's form was built for.
func StepTranslation(title i18n.Phrase, fields ...any) Step {
	return Step{
		title: func() components.IsComponent { return element.Translation(title) },
		titleIn: func(language i18n.Language) string {
			if language == "" {
				return title.String()
			}
			return title.In(language)
		},
		fields: fields,
	}
}
