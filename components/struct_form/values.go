package struct_form

import (
	"net/url"
	"reflect"
	"strconv"
	"strings"
	"time"
)

// The layouts the date and time controls write their values in.
const (
	layoutDate          = "2006-01-02"
	layoutTime          = "15:04"
	layoutDateTimeLocal = "2006-01-02T15:04"
	layoutMonth         = "2006-01"
)

// format writes a field's value as its control writes it. A time that
// is not set is empty.
func format(field Field, value reflect.Value) string {
	if field.isTime {
		moment := value.Interface().(time.Time)
		if moment.IsZero() {
			return ""
		}
		return moment.Format(timeLayout(field.Control))
	}
	switch field.kind {
	case reflect.String:
		return value.String()
	case reflect.Bool:
		return strconv.FormatBool(value.Bool())
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(value.Int(), 10)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return strconv.FormatUint(value.Uint(), 10)
	case reflect.Float32, reflect.Float64:
		return strconv.FormatFloat(value.Float(), 'f', -1, value.Type().Bits())
	}
	return ""
}

// timeLayout is the layout a control writes a time in.
func timeLayout(control Control) string {
	switch control {
	case ControlTime:
		return layoutTime
	case ControlDateTimeLocal:
		return layoutDateTimeLocal
	case ControlMonth:
		return layoutMonth
	}
	return layoutDate
}

// Fill reads submitted values into the struct, each field from the name
// it is submitted under. A value that does not read as its field's type
// leaves the field as it was; Check then reports what is missing. An
// unticked checkbox sends nothing, so it reads as false.
func (structForm *Form[Value]) Fill(values url.Values) *Form[Value] {
	root := reflect.ValueOf(structForm.value).Elem()
	for _, field := range structForm.fields {
		target := root.FieldByIndex(field.index)
		submitted, sent := values[field.Name]
		if field.kind == reflect.Bool && !field.isTime {
			target.SetBool(sent && len(submitted) > 0 && submitted[0] != "false")
			continue
		}
		if !sent || len(submitted) == 0 {
			continue
		}
		parse(field, target, strings.TrimSpace(submitted[0]))
	}
	return structForm
}

// parse sets target from text, when text reads as its type.
func parse(field Field, target reflect.Value, text string) {
	if field.isTime {
		if text == "" {
			target.Set(reflect.ValueOf(time.Time{}))
		} else if moment, err := time.Parse(timeLayout(field.Control), text); err == nil {
			target.Set(reflect.ValueOf(moment))
		}
		return
	}
	switch field.kind {
	case reflect.String:
		target.SetString(text)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if number, err := strconv.ParseInt(text, 10, target.Type().Bits()); err == nil {
			target.SetInt(number)
		}
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		if number, err := strconv.ParseUint(text, 10, target.Type().Bits()); err == nil {
			target.SetUint(number)
		}
	case reflect.Float32, reflect.Float64:
		if number, err := strconv.ParseFloat(text, target.Type().Bits()); err == nil {
			target.SetFloat(number)
		}
	}
}
