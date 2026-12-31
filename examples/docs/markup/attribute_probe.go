package markup

import (
	"reflect"
	"sort"
	"strconv"
	"strings"
)

// probedMethod is one method of a builder and what calling it does: the
// attributes it writes, with the value it wrote for the sample argument.
type probedMethod struct {
	Name       string
	Attributes []string
	// Gated holds the value of the builder's Type the method needed before
	// it wrote anything, such as "checkbox" for Checked; "" when it
	// needed none.
	Gated string
}

// builderMethods are the methods every builder has, which write no
// attribute of the element's own.
var builderMethods = map[string]bool{
	"Children": true, "Component": true, "Element": true, "Render": true, "GetNode": true,
	"AddAttribute": true, "AddAttributeBool": true, "RemoveAttribute": true, "GetAttribute": true, "GetData": true,
	"As": true, "InsideHead": true, "ClassName": true, "ChangeTagName": true, "Style": true, "PreferredClassName": true, "PrefixCss": true, "CSSProperty": true,
}

// probeBuilder calls each method of the builder make returns, on a fresh
// builder each time with sample arguments, and records the attributes the
// call added. A method that writes nothing is tried again after Type is
// set to each value typeValues offers, since some input attributes apply
// to some types only.
func probeBuilder(make func() any, typeValues []string) []probedMethod {
	builderType := reflect.TypeOf(make())
	var methods []probedMethod
	for index := range builderType.NumMethod() {
		method := builderType.Method(index)
		if builderMethods[method.Name] {
			continue
		}
		probed := probedMethod{Name: method.Name, Attributes: written(make(), method.Name, "")}
		if len(probed.Attributes) == 0 && method.Name != "Type" {
			for _, value := range typeValues {
				if attributes := written(make(), method.Name, value); len(attributes) > 0 {
					probed.Attributes, probed.Gated = attributes, value
					break
				}
			}
		}
		methods = append(methods, probed)
	}
	sort.Slice(methods, func(i, j int) bool { return methods[i].Name < methods[j].Name })
	return methods
}

// written calls one method of builder, after setting its Type to
// typeValue if one is given, and returns the attributes the call added or
// changed, as name="value", sorted.
func written(builder any, methodName string, typeValue string) (attributes []string) {
	defer func() {
		if recover() != nil {
			attributes = nil
		}
	}()
	value := reflect.ValueOf(builder)
	if typeValue != "" {
		setType := value.MethodByName("Type")
		setType.Call([]reflect.Value{reflect.ValueOf(typeValue).Convert(setType.Type().In(0))})
	}
	before := attributesOf(builder)
	method := value.MethodByName(methodName)
	method.Call(sampleArguments(method.Type()))
	for name, written := range attributesOf(builder) {
		if previous, found := before[name]; !found || previous != written {
			attributes = append(attributes, name+`="`+written+`"`)
		}
	}
	sort.Strings(attributes)
	return attributes
}

// attributesOf reads the attributes of a builder's element.
func attributesOf(builder any) map[string]string {
	element := reflect.ValueOf(builder).MethodByName("Element").Call(nil)[0].Interface().(*HtmlElement)
	attributes := map[string]string{}
	for _, attribute := range element.GetNode().Attr {
		if !strings.HasPrefix(attribute.Key, "data-style") && attribute.Key != "data-classname" {
			attributes[attribute.Key] = attribute.Val
		}
	}
	return attributes
}

// sampleArguments are arguments of the types a method takes: a word for a
// string, 2 for a number, true for a flag, one of each for a variadic
// parameter of those kinds, and the zero value otherwise.
func sampleArguments(methodType reflect.Type) []reflect.Value {
	var arguments []reflect.Value
	for index := range methodType.NumIn() {
		parameter := methodType.In(index)
		if methodType.IsVariadic() && index == methodType.NumIn()-1 {
			if sample, found := sampleOf(parameter.Elem()); found {
				arguments = append(arguments, sample)
			}
			continue
		}
		sample, found := sampleOf(parameter)
		if !found {
			sample = reflect.Zero(parameter)
		}
		arguments = append(arguments, sample)
	}
	return arguments
}

// sampleNumber is a number that prints itself, for methods that take a
// fmt.Stringer.
type sampleNumber int

func (number sampleNumber) String() string { return strconv.Itoa(int(number)) }

// interfaceSamples are values tried, in order, for a parameter of an
// interface type: the first that implements it is used.
var interfaceSamples = []any{sampleNumber(2), InputImage, Text("value")}

// sampleOf is a sample value of a simple type, or of an interface one of
// interfaceSamples implements.
func sampleOf(kind reflect.Type) (reflect.Value, bool) {
	if kind.Kind() == reflect.Interface {
		for _, sample := range interfaceSamples {
			if reflect.TypeOf(sample).Implements(kind) {
				return reflect.ValueOf(sample), true
			}
		}
		return reflect.Value{}, false
	}
	switch kind.Kind() {
	case reflect.String:
		return reflect.ValueOf("value").Convert(kind), true
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Float32, reflect.Float64:
		return reflect.ValueOf(2).Convert(kind), true
	case reflect.Bool:
		return reflect.ValueOf(true).Convert(kind), true
	}
	return reflect.Value{}, false
}
