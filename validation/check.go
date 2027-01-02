package validation

import (
	"fmt"
	"net/mail"
	"net/url"
	"reflect"
	"slices"
	"strings"
	"unicode/utf8"
)

// Check checks value, a struct or a pointer to one, by its fields'
// validate tags, and gives what failed, or nothing. A tag that names no
// rule gomix knows, or a rule that does not fit its field, panics, as a
// mistake in the program rather than in what was sent.
func Check(value any) Errors {
	reflected := reflect.ValueOf(value)
	for reflected.Kind() == reflect.Pointer {
		if reflected.IsNil() {
			return nil
		}
		reflected = reflected.Elem()
	}
	if reflected.Kind() != reflect.Struct {
		return nil
	}
	var failures Errors
	checkStruct(reflected, "", &failures)
	return failures
}

// checkStruct checks the fields of structure, naming them after prefix.
func checkStruct(structure reflect.Value, prefix string, failures *Errors) {
	for _, field := range planOf(structure.Type()) {
		item, err := structure.FieldByIndexErr(field.index)
		if err != nil {
			continue
		}
		name := prefix + field.name
		if field.nested {
			for item.Kind() == reflect.Pointer {
				if item.IsNil() {
					break
				}
				item = item.Elem()
			}
			if item.Kind() == reflect.Struct {
				checkStruct(item, name+".", failures)
			}
			continue
		}
		if failure, failed := field.check(item, structure); failed {
			failure.Field = name
			*failures = append(*failures, failure)
		}
	}
}

// check is the first of the field's rules that item fails, within
// structure, if any.
func (field fieldPlan) check(item, structure reflect.Value) (FieldError, bool) {
	for item.Kind() == reflect.Pointer && !item.IsNil() {
		item = item.Elem()
	}
	empty := isEmpty(item)
	for _, rule := range field.rules {
		if rule.kind == RuleRequired {
			if empty {
				return FieldError{Rule: RuleRequired, Message: Messages.Required()}, true
			}
			continue
		}
		if empty {
			return FieldError{}, false
		}
		if failure, failed := rule.check(item, structure); failed {
			return failure, true
		}
	}
	return FieldError{}, false
}

// check is how item fails rule, if it does.
func (rule fieldRule) check(item, structure reflect.Value) (FieldError, bool) {
	fail := func(message FieldError) (FieldError, bool) { return message, true }
	switch rule.kind {
	case RuleMinimum:
		if number(item) < rule.number {
			return fail(FieldError{Rule: rule.kind, Message: Messages.Minimum(rule.text)})
		}
	case RuleMaximum:
		if number(item) > rule.number {
			return fail(FieldError{Rule: rule.kind, Message: Messages.Maximum(rule.text)})
		}
	case RuleMinimumLength:
		if length := lengthOf(item); length < rule.count {
			if item.Kind() == reflect.String {
				return fail(FieldError{Rule: rule.kind, Message: Messages.MinimumLength(rule.count)})
			}
			return fail(FieldError{Rule: rule.kind, Message: Messages.MinimumCount(rule.count)})
		}
	case RuleMaximumLength:
		if length := lengthOf(item); length > rule.count {
			if item.Kind() == reflect.String {
				return fail(FieldError{Rule: rule.kind, Message: Messages.MaximumLength(rule.count)})
			}
			return fail(FieldError{Rule: rule.kind, Message: Messages.MaximumCount(rule.count)})
		}
	case RuleEmail:
		if !isEmail(item.String()) {
			return fail(FieldError{Rule: rule.kind, Message: Messages.Email()})
		}
	case RuleWebAddress:
		if !isWebAddress(item.String()) {
			return fail(FieldError{Rule: rule.kind, Message: Messages.WebAddress()})
		}
	case RuleOneOf:
		if !slices.Contains(rule.options, fmt.Sprint(item.Interface())) {
			return fail(FieldError{Rule: rule.kind, Message: Messages.OneOf()})
		}
	case RulePattern:
		if !rule.pattern.MatchString(item.String()) {
			return fail(FieldError{Rule: rule.kind, Message: Messages.Pattern()})
		}
	case RuleSameAs:
		other := structure.FieldByIndex(rule.other)
		if !item.Equal(other) {
			return fail(FieldError{Rule: rule.kind, Message: Messages.SameAs()})
		}
	}
	return FieldError{}, false
}

// isEmpty is whether item holds nothing: no text but spaces, zero, false,
// no items, or nil.
func isEmpty(item reflect.Value) bool {
	switch item.Kind() {
	case reflect.String:
		return strings.TrimSpace(item.String()) == ""
	case reflect.Slice, reflect.Map, reflect.Array:
		return item.Len() == 0
	case reflect.Invalid:
		return true
	}
	return item.IsZero()
}

// number is item's value as a float, for a number of any kind.
func number(item reflect.Value) float64 {
	switch item.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return float64(item.Int())
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return float64(item.Uint())
	}
	return item.Float()
}

// lengthOf is how many characters item's text has, or how many items it
// holds.
func lengthOf(item reflect.Value) int {
	if item.Kind() == reflect.String {
		return utf8.RuneCountInString(item.String())
	}
	return item.Len()
}

// isEmail is whether text is a bare email address, with no name around it.
func isEmail(text string) bool {
	address, err := mail.ParseAddress(text)
	return err == nil && address.Name == "" && address.Address == text
}

// isWebAddress is whether text is an absolute http or https address.
func isWebAddress(text string) bool {
	address, err := url.Parse(text)
	return err == nil && (address.Scheme == "http" || address.Scheme == "https") && address.Host != ""
}
