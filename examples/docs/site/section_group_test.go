package site

import (
	"slices"
	"testing"
)

// The navigation's groups hold every section once, in navigation order,
// so the bar and the menu leave none out.
func TestNavigationGroupsHoldEverySectionInOrder(t *testing.T) {
	var grouped []SiteSection
	names := map[string]bool{}
	for _, group := range navigationGroups {
		if names[group.Name] {
			t.Errorf("two groups are named %q", group.Name)
		}
		names[group.Name] = true
		grouped = append(grouped, group.Sections...)
	}
	if !slices.Equal(grouped, sections) {
		t.Errorf("the groups hold %v, not the sections %v", grouped, sections)
	}
	for _, section := range sections {
		if section.Tagline.String() == "" {
			t.Errorf("%s has no tagline for the navigation", section.Title)
		}
	}
}
