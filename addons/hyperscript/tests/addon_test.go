package hyperscript_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/raitucarp/gomix"
	"github.com/raitucarp/gomix/addons/hyperscript"
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

func TestAddonLoadsHyperscript(t *testing.T) {
	directory := t.TempDir()
	gomix.App(
		gomix.Static(directory),
		gomix.Web(
			gomix.WebAddons(hyperscript.Addon("0.9.14")),
			gomix.PageAt("/", gomix.PageComponent(func(page *gomix.Page) components.IsComponent {
				return element.Text("hello")
			})),
		),
	)
	page, err := os.ReadFile(filepath.Join(directory, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	want := "https://cdn.jsdelivr.net/npm/hyperscript.org@0.9.14/dist/_hyperscript.min.js"
	if !strings.Contains(string(page), "<script src="+want+">") {
		t.Errorf("page has no hyperscript script %s", want)
	}
}
