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
	if found["Accept"] != `accept="image/*"` || found["Max"] != `max="2"` || found["Min"] != `min="2"` {
		t.Errorf("Accept, Max and Min write %q, %q and %q", found["Accept"], found["Max"], found["Min"])
	}
}
