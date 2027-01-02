package struct_form

import (
	"reflect"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/raitucarp/gomix/components/internal/messages"
	"github.com/raitucarp/gomix/i18n"
)

// Check repeats the browser's checks on the server, on the struct as it
// is now: required, minlength, maxlength, min and max. It returns an
// error for each field that fails, naming the field by its label in
// language. Like the browser, it checks the lengths of text only when
// there is text. Pattern is left to the browser and to the app's own
// validator, which Describe hands the pattern to.
func (structForm *Form[Value]) Check(language i18n.Language) FieldErrors {
	errors := FieldErrors{}
	root := reflect.ValueOf(structForm.value).Elem()
	for _, field := range structForm.fields {
		if phrase, failed := structForm.checkField(field, root.FieldByIndex(field.index), language); failed {
			errors[field.Name] = phrase
		}
	}
	return errors
}

// checkField checks one field and returns the first error it finds.
func (structForm *Form[Value]) checkField(field Field, value reflect.Value, language i18n.Language) (i18n.Phrase, bool) {
	label := structForm.labelIn(field, language)
	if field.Required && isEmpty(field, value) {
		return messages.Messages.FieldRequired(label), true
	}
	if field.kind == reflect.String && !field.isTime && value.String() != "" {
		length := utf8.RuneCountInString(value.String())
		if field.MinimumLength > 0 && length < field.MinimumLength {
			return messages.Messages.AtLeastCharacters(label, field.MinimumLength), true
		}
		if field.MaximumLength > 0 && length > field.MaximumLength {
			return messages.Messages.AtMostCharacters(label, field.MaximumLength), true
		}
	}
	if field.Minimum != "" && compare(field, value, field.Minimum) < 0 {
		return messages.Messages.AtLeastValue(label, field.Minimum), true
	}
	if field.Maximum != "" && compare(field, value, field.Maximum) > 0 {
		return messages.Messages.AtMostValue(label, field.Maximum), true
	}
	return i18n.Phrase{}, false
}

// labelIn is a field's label in language: its translated label, or its
// label tag.
func (structForm *Form[Value]) labelIn(field Field, language i18n.Language) string {
	if phrase, translated := structForm.labels[field.Name]; translated {
		return phrase.In(language)
	}
	return field.label
}

// isEmpty reports whether a field holds nothing a required check
// accepts.
func isEmpty(field Field, value reflect.Value) bool {
	switch {
	case field.isTime:
		return value.Interface().(time.Time).IsZero()
	case field.kind == reflect.String:
		return strings.TrimSpace(value.String()) == ""
	case field.kind == reflect.Bool:
		return !value.Bool()
	}
	return false
}

// compare compares a number or time field with a bound written as its
// control writes it: below zero when the value is less. A value or bound
// that is not set or does not read compares as equal, so it never fails.
func compare(field Field, value reflect.Value, bound string) int {
	if field.isTime {
		moment := value.Interface().(time.Time)
		limit, err := time.Parse(timeLayout(field.Control), bound)
		if err != nil || moment.IsZero() {
			return 0
		}
		return moment.Compare(limit)
	}
	limit, err := strconv.ParseFloat(bound, 64)
	if err != nil {
		return 0
	}
	var number float64
	switch {
	case value.CanInt():
		number = float64(value.Int())
	case value.CanUint():
		number = float64(value.Uint())
	case value.CanFloat():
		number = value.Float()
	default:
		return 0
	}
	switch {
	case number < limit:
		return -1
	case number > limit:
		return 1
	}
	return 0
}
