package validation

import (
	"strings"

	"github.com/raitucarp/gomix/i18n"
)

// FieldError is what is wrong with one field: its name as it is sent,
// the rule it broke, and the message to show, in any language.
type FieldError struct {
	Field   string
	Rule    Rule
	Message i18n.Phrase
}

// Fail is a failure a Validate method found in field, beyond what the
// tags check, with message to show:
//
//	func (booking Booking) Validate() error {
//		if booking.Leaving.Before(booking.Arriving) {
//			return validation.Errors{validation.Fail("leaving", Messages.LeavingBeforeArriving())}
//		}
//		return nil
//	}
func Fail(field string, message i18n.Phrase) FieldError {
	return FieldError{Field: field, Rule: RuleCustom, Message: message}
}

// Error is the field's name and message, in the message's source
// language.
func (failure FieldError) Error() string {
	return failure.Field + ": " + failure.Message.String()
}

// Errors are the fields that failed their checks, in the order found.
type Errors []FieldError

// Error lists the failures, in their messages' source language.
func (errors Errors) Error() string {
	texts := make([]string, len(errors))
	for index, failure := range errors {
		texts[index] = failure.Error()
	}
	return strings.Join(texts, "; ")
}

// For is the first failure of the field named field, and whether it has
// one.
func (errors Errors) For(field string) (FieldError, bool) {
	for _, failure := range errors {
		if failure.Field == field {
			return failure, true
		}
	}
	return FieldError{}, false
}

// Err is errors as an error, or nil when there are none: return it from a
// Validate method, since Errors with nothing in it is still not a nil
// error.
func (errors Errors) Err() error {
	if len(errors) == 0 {
		return nil
	}
	return errors
}

// Unreadable is the failure of field when what was sent for it could not
// be read at all, such as letters for a number.
func Unreadable(field string) FieldError {
	return FieldError{Field: field, Rule: RuleInvalid, Message: Messages.Invalid()}
}
