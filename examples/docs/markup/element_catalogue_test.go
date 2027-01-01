package markup

import (
	"strings"
	"testing"
)

// Every element of the catalogue is a function of the element package,
// and each is listed once.
func TestCatalogueMatchesTheElementPackage(t *testing.T) {
	reference := elementPackage()
	listed := map[string]bool{}
	for _, group := range elementCatalogue {
		for _, element := range group.Entries {
			if listed[element.Function] {
				t.Errorf("%s is listed twice", element.Function)
			}
			listed[element.Function] = true
			if builderOf(reference.documented, element.Function) == "" {
				t.Errorf("%s is not a function of the element package", element.Function)
			}
		}
	}
	for function := range elementBuilders {
		if !listed[function] {
			t.Errorf("the element package has %s, which the catalogue leaves out", function)
		}
	}
}

// Every attribute the pages list says what it does, and every tag with
// attributes is an element of the catalogue.
func TestEveryAttributeIsDescribed(t *testing.T) {
	tags := map[string]bool{}
	for _, group := range elementCatalogue {
		for _, element := range group.Entries {
			tags[element.Tag] = true
		}
	}
	for tag, attributes := range elementAttributes {
		if !tags[tag] {
			t.Errorf("attributes are listed for <%s>, which no element makes", tag)
		}
		for _, attribute := range attributes {
			if describeAttribute(tag, attribute) == "" {
				t.Errorf("<%s> %s has no description", tag, attribute)
			}
		}
	}
	for _, attribute := range globalAttributes {
		if attributeDescriptions[attribute] == "" {
			t.Errorf("the global attribute %s has no description", attribute)
		}
	}
}

// The probe finds the attribute each method writes, including those that
// apply to some input types only.
func TestProbeFindsTheAttributes(t *testing.T) {
	writes := func(function string, method string) string {
		for _, probed := range probeElement(function, builderOf(elementPackage().documented, function)) {
			if probed.Name == method {
				return strings.Join(probed.Attributes, " ") + " " + probed.Gated
			}
		}
		return ""
	}
	if got := writes("A", "Href"); !strings.HasPrefix(got, `href="value"`) {
		t.Errorf("A Href writes %q", got)
	}
	if got := writes("Input", "Checked"); got != `checked="" checkbox` {
		t.Errorf("Input Checked writes %q, want checked once Type is checkbox", got)
	}
}

// Methods that take an interface value are probed too.
func TestProbeSamplesInterfaces(t *testing.T) {
	found := map[string]string{}
	for _, probed := range probeElement("Input", builderOf(elementPackage().documented, "Input")) {
		found[probed.Name] = strings.Join(probed.Attributes, " ")
	}
	if found["Accept"] != `accept="image/*"` {
		t.Errorf("Accept writes %q", found["Accept"])
	}
}

// Every element has an example, and every example belongs to an element.
func TestEveryElementHasAnExample(t *testing.T) {
	listed := map[string]bool{}
	for _, group := range elementCatalogue {
		for _, element := range group.Entries {
			listed[element.Function] = true
			if elementExamples[element.Function] == nil {
				t.Errorf("%s has no example", element.Function)
			}
		}
	}
	for function := range elementExamples {
		if !listed[function] {
			t.Errorf("the example of %s belongs to no element of the catalogue", function)
		}
	}
}

// Every method that writes an attribute has an example that writes it.
func TestEveryAttributeMethodHasAnExample(t *testing.T) {
	reference := elementPackage()
	for _, group := range elementCatalogue {
		for _, element := range group.Entries {
			for _, method := range probeElement(element.Function, builderOf(reference.documented, element.Function)) {
				if len(method.Attributes) == 0 {
					continue
				}
				example, found := methodExamples[element.Function+"."+method.Name]
				if !found {
					t.Errorf("%s.%s has no example", element.Function, method.Name)
					continue
				}
				name, _, _ := strings.Cut(method.Attributes[0], "=")
				if rendered := example.Make().Element().Render(); !strings.Contains(rendered, " "+name) {
					t.Errorf("the example of %s.%s renders %s, without %s", element.Function, method.Name, rendered, name)
				}
			}
		}
	}
}

// Every kind of element names the file of its examples, for the Code
// button of its element pages.
func TestEveryKindHasAnExampleFile(t *testing.T) {
	for _, group := range elementCatalogue {
		if exampleFiles[group.Path] == "" {
			t.Errorf("%s has no example file", group.Group.Title)
		}
	}
}
