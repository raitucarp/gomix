package reference

import (
	"reflect"
	"testing"
)

func TestSummaryDropsThePackageName(t *testing.T) {
	documented := ReferencePackage{Name: "button", Synopsis: "Package button renders a button."}
	if got := summary(documented); got != "Renders a button." {
		t.Errorf("summary = %q", got)
	}
}

func TestOverviewLeavesOutTheLead(t *testing.T) {
	documented := ReferencePackage{
		Synopsis:      "Package x does one thing.",
		Documentation: []CommentBlock{{Kind: BlockParagraph, Text: "Package x does one thing. It does it well."}},
	}
	got := overviewOf(documented)
	if len(got) != 1 || got[0].Text != "It does it well." {
		t.Errorf("overview = %+v", got)
	}
}

func TestShortSignatureDropsTheReceiver(t *testing.T) {
	method := ReferenceItem{Kind: DeclarationMethod, Name: "Root.Size", Declaration: "func (root *Root) Size(size Size) *Root"}
	if got := shortSignature(method); got != "Size(size Size) *Root" {
		t.Errorf("short signature = %q", got)
	}
}

func TestEveryItemIsListed(t *testing.T) {
	documented := ReferencePackage{
		Functions: []ReferenceItem{{Name: "F"}},
		Types:     []ReferenceType{{ReferenceItem: ReferenceItem{Name: "T"}, Constructors: []ReferenceItem{{Name: "NewT"}}, Methods: []ReferenceItem{{Name: "T.M"}}}},
	}
	var names []string
	for _, item := range documented.Items() {
		names = append(names, item.Name)
	}
	if !reflect.DeepEqual(names, []string{"F", "T", "NewT", "T.M"}) {
		t.Errorf("items = %v", names)
	}
}

func TestOversizedFileSplitsByInitial(t *testing.T) {
	groups := map[string][]ReferenceItem{
		"props": {{Name: "Bg"}, {Name: "Accent"}, {Name: "Border"}},
		"size":  {{Name: "W"}},
	}
	keys, groups := splitByInitial([]string{"props", "size"}, groups, "props")
	if !reflect.DeepEqual(keys, []string{"props A", "props B", "size"}) || len(groups["props B"]) != 2 {
		t.Errorf("keys = %v, groups = %v", keys, groups)
	}
}

func TestShortTitleDropsTheGroupPrefix(t *testing.T) {
	for slug, want := range map[string]string{
		"components/button":       "button",
		"addons/google-fonts":     "google-fonts",
		"components":              "",
		"theme/presets/openprops": "",
	} {
		if got := shortTitle(slug); got != want {
			t.Errorf("shortTitle(%q) = %q, want %q", slug, got, want)
		}
	}
}

// Within a group, no two packages share a sidebar label.
func TestSidebarLabelsAreUnambiguous(t *testing.T) {
	seen := map[string]string{}
	for _, documented := range packages {
		slug := documented.Slug()
		label := shortTitle(slug)
		if label == "" {
			label = slug
		}
		key := packageGroup(slug).Title.String() + "/" + label
		if other, found := seen[key]; found {
			t.Errorf("%s and %s are both labelled %q in %s", other, slug, label, packageGroup(slug).Title)
		}
		seen[key] = slug
	}
}
