package gomix

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// A static site holds its fragments too: one at its own path, one with a
// variable at the paths it lists, and none for a variable path without any.
func TestStaticGenerationWritesFragments(t *testing.T) {
	dir := t.TempDir()
	app := newApplication(
		Static(dir),
		Web(
			PageAt("/", PageTitle("Home")),
			FragmentAt("/search/list/", FragmentComponent(func(*Fragment) components.IsComponent {
				return components.Component(element.Ul(element.Li(element.Text("Button"))))
			})),
			FragmentAt("/source/{name}", FragmentComponent(func(fragment *Fragment) components.IsComponent {
				return components.Component(element.P(element.Text("source of " + fragment.Request().PathValue("name"))))
			}), FragmentStaticGenerationPath("/source/landing")),
			FragmentAt("/unlisted/{name}", FragmentComponent(func(*Fragment) components.IsComponent {
				return components.Component(element.P(element.Text("never written")))
			})),
		),
	)

	app.generateSSG()

	list := readFile(t, filepath.Join(dir, "search", "list", "index.html"))
	if !strings.Contains(list, "Button") || strings.Contains(list, "<html") {
		t.Errorf("the search list fragment is not written as a fragment: %q", list)
	}
	source := readFile(t, filepath.Join(dir, "source", "landing", "index.html"))
	if !strings.Contains(source, "source of landing") {
		t.Errorf("the listed path of a variable fragment is not written: %q", source)
	}
	if _, err := os.Stat(filepath.Join(dir, "unlisted")); !os.IsNotExist(err) {
		t.Errorf("a variable fragment with no listed paths was written: %v", err)
	}
}
