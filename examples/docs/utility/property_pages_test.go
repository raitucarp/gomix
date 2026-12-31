package utility

import (
	"strings"
	"testing"
)

// Every utility a family names is called on its property's page, so no
// utility is left out of the Styles section.
func TestEveryUtilityIsCalled(t *testing.T) {
	for _, category := range utilityCategories {
		for _, family := range category.Families {
			called := map[string]bool{}
			for _, call := range propertyCalls[family.Property] {
				name, _, _ := strings.Cut(call.Source, "(")
				called[name] = true
			}
			for _, name := range family.Utilities {
				if !called[name] {
					t.Errorf("%s: %s is not called on its page", family.Property, name)
				}
			}
		}
	}
}

// Every property has a description and a page of its own.
func TestEveryPropertyHasAPage(t *testing.T) {
	slugs := map[string]string{}
	for _, category := range utilityCategories {
		for _, family := range category.Families {
			if propertyDescriptions[family.Property] == "" {
				t.Errorf("%s has no description", family.Property)
			}
			slug := propertySlug(family.Property)
			if other, taken := slugs[slug]; taken {
				t.Errorf("%s and %s share the page /styles/%s", family.Property, other, slug)
			}
			slugs[slug] = family.Property
		}
	}
	if slugs["any-property"] == "" {
		t.Error("Any property has no page")
	}
}

// Every call writes CSS.
func TestEveryCallWritesCSS(t *testing.T) {
	for property, calls := range propertyCalls {
		for _, call := range calls {
			if Declarations(call.Make()) == "" {
				t.Errorf("%s: %s writes no CSS", property, call.Source)
			}
		}
	}
}
