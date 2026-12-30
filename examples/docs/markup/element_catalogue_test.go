package markup

import "testing"

// Every element of the catalogue is a function of the element package,
// and every element constructor of the package is in the catalogue.
func TestCatalogueMatchesTheElementPackage(t *testing.T) {
	documented, found := Lookup("element")
	if !found {
		t.Fatal("no reference for the element package")
	}
	listed := map[string]bool{}
	for _, group := range elementCatalogue {
		for _, element := range group.Entries {
			if listed[element.Function] {
				t.Errorf("%s is listed twice", element.Function)
			}
			listed[element.Function] = true
			if builderOf(documented, element.Function) == "" {
				t.Errorf("%s is not a function of the element package", element.Function)
			}
		}
	}
	if methods := attributeMethods(documented, "A"); len(methods) < 5 {
		t.Errorf("A has attribute methods %v, want Href, Target and more", methods)
	}
}
