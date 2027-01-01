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
			gomix.WebAddons(htmx.Addon()),
			gomix.PageAt("/", gomix.PageComponent(func(page *gomix.Page) components.IsComponent {
				return element.Text("hello")
			})),
		),
	)
	page, err := os.ReadFile(filepath.Join(directory, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	want := "https://cdn.jsdelivr.net/npm/htmx.org@2.0.11/dist/htmx.min.js"
	if !strings.Contains(string(page), "<script src="+want+">") {
		t.Errorf("page has no htmx script %s", want)
	}
}

func TestExtensionAddonLoadsEachExtensionAfterHtmx(t *testing.T) {
	directory := t.TempDir()
	gomix.App(
		gomix.Static(directory),
		gomix.Web(
			gomix.WebAddons(
				htmx.ExtensionAddon(htmx.ExtensionWebSocket, "json-enc", htmx.ExtensionServerSentEvents),
				htmx.ExtensionAddon(htmx.ExtensionWebSocket),
			),
			gomix.PageAt("/", gomix.PageComponent(func(page *gomix.Page) components.IsComponent {
				return element.Text("hello")
			})),
		),
	)
	page, err := os.ReadFile(filepath.Join(directory, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	scripts := []string{
		"https://cdn.jsdelivr.net/npm/htmx.org@2.0.11/dist/htmx.min.js",
		"https://cdn.jsdelivr.net/npm/htmx-ext-ws@2.0.4/dist/ws.min.js",
		"https://cdn.jsdelivr.net/npm/htmx-ext-json-enc@2/dist/json-enc.min.js",
		"https://cdn.jsdelivr.net/npm/htmx-ext-sse@2.2.4/dist/sse.min.js",
	}
	previous := -1
	for _, script := range scripts {
		tag := "<script src=" + script + ">"
		at := strings.Index(string(page), tag)
		if at <= previous {
			t.Errorf("%s is missing or out of order", script)
		}
		if strings.Count(string(page), tag) > 1 {
			t.Errorf("%s is loaded more than once", script)
		}
		previous = at
	}
}
