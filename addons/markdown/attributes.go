package markdown

import (
	"reflect"
	"strconv"
	"strings"

	"github.com/raitucarp/gomix/element"
	"golang.org/x/net/html"
)

// applyAttributes calls, for each attribute of a tag, the method of the
// component it names, and keeps the attribute on the element when no
// method takes it and it is safe to keep or HTML is allowed.
func applyAttributes(component reflect.Value, built *element.HtmlElement, attributes []html.Attribute, allowHTML bool) {
	methods := map[string]reflect.Value{}
	for index := range component.NumMethod() {
		methods[normalName(component.Type().Method(index).Name)] = component.Method(index)
	}
	for _, attribute := range attributes {
		if callMethod(methods, attribute) {
			continue
		}
		if allowHTML || safeAttribute(attribute.Key) {
			built.AddAttribute(attribute.Key, attribute.Val)
		}
	}
}

// callMethod calls the method an attribute names, if there is one: for
// size="lg" SizeLg(), then Size with the value converted to its parameter;
// for an attribute with no value, the method of that name alone.
func callMethod(methods map[string]reflect.Value, attribute html.Attribute) bool {
	if attribute.Val == "" {
		if method, found := methods[normalName(attribute.Key)]; found && method.Type().NumIn() == 0 {
			method.Call(nil)
			return true
		}
	}
	if method, found := methods[normalName(attribute.Key+attribute.Val)]; found && method.Type().NumIn() == 0 {
		method.Call(nil)
		return true
	}
	method, found := methods[normalName(attribute.Key)]
	if !found || method.Type().NumIn() != 1 || method.Type().IsVariadic() {
		return false
	}
	argument, converted := convertValue(attribute.Val, method.Type().In(0))
	if converted {
		method.Call([]reflect.Value{argument})
	}
	return converted
}

// convertValue converts an attribute's text to a parameter of the given
// type: a string or named string, a bool, or a number.
func convertValue(text string, parameter reflect.Type) (reflect.Value, bool) {
	value := reflect.New(parameter).Elem()
	switch parameter.Kind() {
	case reflect.String:
		value.SetString(text)
	case reflect.Bool:
		truth, err := strconv.ParseBool(text)
		if text == "" {
			truth, err = true, nil
		}
		if err != nil {
			return value, false
		}
		value.SetBool(truth)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		number, err := strconv.ParseInt(text, 10, 64)
		if err != nil || value.OverflowInt(number) {
			return value, false
		}
		value.SetInt(number)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		number, err := strconv.ParseUint(text, 10, 64)
		if err != nil || value.OverflowUint(number) {
			return value, false
		}
		value.SetUint(number)
	case reflect.Float32, reflect.Float64:
		number, err := strconv.ParseFloat(text, 64)
		if err != nil {
			return value, false
		}
		value.SetFloat(number)
	default:
		return value, false
	}
	return value, true
}

// normalName is a name in lower case without dashes or underscores, so
// loading-text, loadingtext and LoadingText match.
func normalName(name string) string {
	return strings.NewReplacer("-", "", "_", "").Replace(strings.ToLower(name))
}

// safeAttribute says whether an attribute can be kept from Markdown that
// is not trusted: one that names, labels or describes, never one that runs
// code or loads a resource.
func safeAttribute(name string) bool {
	switch name {
	case "id", "title", "role", "lang", "dir":
		return true
	}
	return strings.HasPrefix(name, "aria-") || strings.HasPrefix(name, "data-")
}
