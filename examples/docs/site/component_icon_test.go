package site

import "testing"

func TestEveryComponentHasAnIcon(t *testing.T) {
	for _, category := range Catalogue {
		for _, name := range category.Components {
			if _, found := componentIcons[name]; !found {
				t.Errorf("%s has no icon in componentIcons", name)
			}
		}
	}
}

func TestComponentPackagesShareTheComponentsIcon(t *testing.T) {
	if PackageIcon("components/checkbox_card") == nil || PackageIcon("addons/chart") == nil || PackageIcon("styles") == nil {
		t.Error("a component, addon or core package has no icon")
	}
}
