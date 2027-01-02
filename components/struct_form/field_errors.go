package struct_form

import "github.com/raitucarp/gomix/i18n"

// FieldErrors are the errors of a submitted form, each keyed by the name
// its field is submitted under.
type FieldErrors map[string]i18n.Phrase
