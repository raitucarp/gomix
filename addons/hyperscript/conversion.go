package hyperscript

import "strconv"

// Conversion is what As turns a value into.
type Conversion string

// The conversions hyperscript knows.
const (
	ConversionArray       Conversion = "Array"
	ConversionBoolean     Conversion = "Boolean"
	ConversionDate        Conversion = "Date"
	ConversionEntries     Conversion = "Entries"
	ConversionFlat        Conversion = "Flat"
	ConversionFloat       Conversion = "Float"
	ConversionFormEncoded Conversion = "FormEncoded"
	ConversionFragment    Conversion = "Fragment"
	ConversionHtml        Conversion = "HTML"
	ConversionInt         Conversion = "Int"
	ConversionJson        Conversion = "JSON"
	ConversionJsonString  Conversion = "JSONString"
	ConversionKeys        Conversion = "Keys"
	ConversionMap         Conversion = "Map"
	ConversionNumber      Conversion = "Number"
	ConversionObject      Conversion = "Object"
	ConversionReversed    Conversion = "Reversed"
	ConversionSet         Conversion = "Set"
	ConversionString      Conversion = "String"
	ConversionUnique      Conversion = "Unique"
	ConversionValues      Conversion = "Values"
)

// ConversionFixed writes a number as text with digits after the point.
func ConversionFixed(digits int) Conversion {
	return Conversion("Fixed:" + strconv.Itoa(digits))
}

// TypeName is a type Asserts checks a value against.
type TypeName string

// The types a value can be asserted to have.
const (
	TypeArray   TypeName = "Array"
	TypeBoolean TypeName = "Boolean"
	TypeElement TypeName = "Element"
	TypeInt     TypeName = "Int"
	TypeNode    TypeName = "Node"
	TypeNumber  TypeName = "Number"
	TypeObject  TypeName = "Object"
	TypeString  TypeName = "String"
)
