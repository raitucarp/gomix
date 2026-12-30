package markup

import (
	"regexp"
	"strings"
	"sync"
)

// namedValue is one constant of a named type: its name and its value.
type namedValue struct {
	Name  string
	Value string
}

// elementReference is what the element pages read from the element
// package's reference: method signatures by builder and the constants of
// each named type.
type elementReference struct {
	documented ReferencePackage
	// signatures maps "builder.Method" to the method's signature without
	// its receiver or result: Href(url string).
	signatures map[string]string
	// constants maps a named type to its constants, in declaration order.
	constants map[string][]namedValue
}

var (
	loadedReference elementReference
	referenceOnce   sync.Once
	// constantLine matches one line of a constant declaration with a
	// string value: Name Type = "value".
	constantLine = regexp.MustCompile(`(?m)^\s*(?:const\s+)?(\w+)\s+(\w+)\s*=\s*"([^"]*)"`)
)

// elementPackage reads the element package's reference once.
func elementPackage() elementReference {
	referenceOnce.Do(func() {
		documented, _ := Lookup("element")
		loadedReference = elementReference{documented: documented, signatures: map[string]string{}, constants: map[string][]namedValue{}}
		for _, group := range documented.Groups {
			for _, item := range group.Items {
				switch item.Kind {
				case DeclarationMethod:
					loadedReference.signatures[item.Name] = signatureOf(item.Declaration)
				case DeclarationConstant:
					for _, match := range constantLine.FindAllStringSubmatch(item.Declaration, -1) {
						loadedReference.constants[match[2]] = append(loadedReference.constants[match[2]], namedValue{Name: match[1], Value: match[3]})
					}
				}
			}
		}
	})
	return loadedReference
}

// signatureOf cuts a method declaration down to its name and parameters:
// "func (a *anchor) Href(url string) *anchor" becomes "Href(url string)".
func signatureOf(declaration string) string {
	_, afterReceiver, found := strings.Cut(declaration, ") ")
	if !found {
		return declaration
	}
	depth := 0
	for index, letter := range afterReceiver {
		switch letter {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return afterReceiver[:index+1]
			}
		}
	}
	return afterReceiver
}

// parameterType is the type of a signature's only or first parameter:
// AnchorTarget for "Target(target AnchorTarget)".
func parameterType(signature string) string {
	_, parameters, _ := strings.Cut(signature, "(")
	parameters = strings.TrimSuffix(parameters, ")")
	first, _, _ := strings.Cut(parameters, ",")
	fields := strings.Fields(first)
	if len(fields) == 0 {
		return ""
	}
	return strings.TrimPrefix(fields[len(fields)-1], "...")
}

// valuesOf lists the constants a parameter type has, as Name (value).
func (reference elementReference) valuesOf(typeName string) string {
	var values []string
	for _, constant := range reference.constants[typeName] {
		values = append(values, constant.Name+" ("+constant.Value+")")
	}
	return strings.Join(values, ", ")
}

// typeValues are the values a builder's Type method can take, to retry
// methods that apply to some types only.
func (reference elementReference) typeValues(builder string) []string {
	var values []string
	for _, constant := range reference.constants[parameterType(reference.signatures[builder+".Type"])] {
		values = append(values, constant.Value)
	}
	return values
}
