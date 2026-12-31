package hyperscript

import (
	"strconv"
	"strings"
	"time"

	"github.com/raitucarp/gomix/value"
)

// Words is text, written as a string hyperscript reads as it is.
func Words(text string) Value { return plain(quote(text)) }

// Template is text joined from parts: Words as they are, and any other
// expression read and written as text in its place.
//
//	Template(Words("Hello, "), name, Words("!"))  // "Hello, " + name + "!"
func Template(parts ...Expression) Value {
	written := make([]string, 0, len(parts)+1)
	if len(parts) == 0 {
		return Words("")
	}
	if _, startsWithWords := wordsOf(parts[0]); !startsWithWords {
		written = append(written, quote(""))
	}
	for _, part := range parts {
		written = append(written, operand(part))
	}
	return compound(strings.Join(written, " + "))
}

// Number is a number.
func Number(number float64) Value { return plain(formatNumber(number)) }

// Boolean is true or false.
func Boolean(boolean bool) Value { return plain(strconv.FormatBool(boolean)) }

// Null is no value at all.
func Null() Value { return plain("null") }

// Array is a list of values.
func Array(items ...Expression) Value { return plain("[" + list(items) + "]") }

// Field is a property of an object literal, or a named argument.
type Field struct {
	name  PropertyName
	value Expression
}

// Named pairs a name with a value, for an object or a command's named
// arguments.
func Named(name PropertyName, value Expression) Field {
	return Field{name: name, value: value}
}

// Object is an object with the fields given.
func Object(fields ...Field) Value { return plain("{" + fieldList(fields) + "}") }

// fieldList writes fields as name: value pairs.
func fieldList(fields []Field) string {
	written := make([]string, len(fields))
	for index, field := range fields {
		written[index] = quote(string(field.name)) + ": " + field.value.HyperscriptExpression()
	}
	return strings.Join(written, ", ")
}

// namedArguments writes fields as named arguments, name: value, with the
// names as hyperscript reads them.
func namedArguments(fields []Field) string {
	written := make([]string, len(fields))
	for index, field := range fields {
		written[index] = string(field.name) + ": " + field.value.HyperscriptExpression()
	}
	return strings.Join(written, ", ")
}

// Duration is a length of time, in milliseconds or seconds.
func Duration(duration time.Duration) Value {
	milliseconds := duration.Milliseconds()
	if milliseconds%1000 == 0 && milliseconds != 0 {
		return plain(strconv.FormatInt(milliseconds/1000, 10) + "s")
	}
	return plain(strconv.FormatInt(milliseconds, 10) + "ms")
}

// Length is a CSS value with its unit, such as 10px or 50%.
func Length(length value.Value) Value { return plain(length.Value()) }

// Lambda is a function of one parameter, written as a block: body is
// given the parameter and returns what the function gives back.
//
//	Lambda(func(item Value) Expression { return item.Times(Number(2)) })  // \ item -> item * 2
func Lambda(body func(parameter Value) Expression) Value {
	parameter := plain(GeneratedName("Parameter"))
	return compound(`\ ` + parameter.source + " -> " + body(parameter).HyperscriptExpression())
}

// LambdaOfTwo is a function of two parameters, written as a block.
func LambdaOfTwo(body func(first Value, second Value) Expression) Value {
	first, second := plain(GeneratedName("Parameter")), plain(GeneratedName("Parameter"))
	return compound(`\ ` + first.source + ", " + second.source + " -> " + body(first, second).HyperscriptExpression())
}

// LambdaWithoutParameters is a function of no parameters, written as a
// block.
func LambdaWithoutParameters(body func() Expression) Value {
	return compound(`\ -> ` + body().HyperscriptExpression())
}

// wordsOf finds the text of an expression made by Words.
func wordsOf(expression Expression) (string, bool) {
	value, isValue := asValue(expression)
	if !isValue || len(value.source) < 2 || value.source[0] != '"' {
		return "", false
	}
	text, err := unquote(value.source)
	return text, err == nil
}

// quote writes text as a double-quoted hyperscript string: backslashes,
// quotes and line breaks escaped, other control characters left out.
func quote(text string) string {
	var written strings.Builder
	written.WriteByte('"')
	for _, character := range text {
		switch character {
		case '\\':
			written.WriteString(`\\`)
		case '"':
			written.WriteString(`\"`)
		case '\n':
			written.WriteString(`\n`)
		case '\r':
			written.WriteString(`\r`)
		case '\t':
			written.WriteString(`\t`)
		default:
			if character >= ' ' {
				written.WriteRune(character)
			}
		}
	}
	written.WriteByte('"')
	return written.String()
}

// unquote reads back a string quote wrote.
func unquote(source string) (string, error) {
	return strconv.Unquote(source)
}

// formatNumber writes a number as briefly as it can be read back.
func formatNumber(number float64) string {
	return strconv.FormatFloat(number, 'f', -1, 64)
}
