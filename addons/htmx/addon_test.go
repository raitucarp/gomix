package htmx_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/raitucarp/gomix"
	"github.com/raitucarp/gomix/addons/htmx"
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

func TestAddonLoadsHtmx(t *testing.T) {
	directory := t.TempDir()
	gomix.App(
		gomix.Static(directory),
		gomix.Web(
			gomix.WebAddons(htmx.Addon("2.0.4")),
			gomix.PageAt("/", gomix.PageComponent(func(page *gomix.Page) components.IsComponent {
				return element.Text("hello")
			})),
		),
	)
	page, err := os.ReadFile(filepath.Join(directory, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	want := "https://cdn.jsdelivr.net/npm/htmx.org@2.0.4/dist/htmx.min.js"
	if !strings.Contains(string(page), "<script src="+want+">") {
		t.Errorf("page has no htmx script %s", want)
	}
}
