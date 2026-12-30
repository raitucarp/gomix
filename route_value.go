package gomix

import (
	"encoding"
	"reflect"
	"strconv"
)

var (
	textMarshaler   = reflect.TypeFor[encoding.TextMarshaler]()
	textUnmarshaler = reflect.TypeFor[encoding.TextUnmarshaler]()
)

// isText tells whether a type writes and reads itself as text, as
// time.Time and netip.Addr do.
func isText(kind reflect.Type) bool {
	return kind.Implements(textMarshaler) && reflect.PointerTo(kind).Implements(textUnmarshaler)
}

// holdsValue tells whether a field of type kind can be a variable of an
// address: a string, a bool, a number or a type that is text. A query
// parameter may also be a slice of those, given once per item.
func holdsValue(kind reflect.Type, inQuery bool) bool {
	if isText(kind) {
		return true
	}
	switch kind.Kind() {
	case reflect.String, reflect.Bool,
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		return true
	case reflect.Slice:
		return inQuery && holdsValue(kind.Elem(), false)
	}
	return false
}

// formatValue writes a variable's value as text.
func formatValue(value reflect.Value) string {
	if isText(value.Type()) {
		text, err := value.Interface().(encoding.TextMarshaler).MarshalText()
		if err != nil {
			return ""
		}
		return string(text)
	}
	switch value.Kind() {
	case reflect.Bool:
		return strconv.FormatBool(value.Bool())
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(value.Int(), 10)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return strconv.FormatUint(value.Uint(), 10)
	case reflect.Float32, reflect.Float64:
		return strconv.FormatFloat(value.Float(), 'g', -1, value.Type().Bits())
	}
	return value.String()
}

// parseValue reads text into value, a settable variable of a type that
// holdsValue accepts.
func parseValue(text string, value reflect.Value) error {
	if isText(value.Type()) {
		return value.Addr().Interface().(encoding.TextUnmarshaler).UnmarshalText([]byte(text))
	}
	switch value.Kind() {
	case reflect.Bool:
		parsed, err := strconv.ParseBool(text)
		if err != nil {
			return err
		}
		value.SetBool(parsed)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		parsed, err := strconv.ParseInt(text, 10, value.Type().Bits())
		if err != nil {
			return err
		}
		value.SetInt(parsed)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		parsed, err := strconv.ParseUint(text, 10, value.Type().Bits())
		if err != nil {
			return err
		}
		value.SetUint(parsed)
	case reflect.Float32, reflect.Float64:
		parsed, err := strconv.ParseFloat(text, value.Type().Bits())
		if err != nil {
			return err
		}
		value.SetFloat(parsed)
	default:
		value.SetString(text)
	}
	return nil
}
