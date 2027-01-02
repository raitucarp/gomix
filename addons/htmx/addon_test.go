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

// staticPage builds a one-page site with the addons given and returns its
// page.
func staticPage(t *testing.T, addons ...gomix.AppParam) string {
	t.Helper()
	directory := t.TempDir()
	gomix.App(
		gomix.Static(directory),
		gomix.Web(
			gomix.WebAddons(addons...),
			gomix.PageAt("/", gomix.PageComponent(func(page *gomix.Page) components.IsComponent {
				return element.Text("hello")
			})),
		),
	)
	page, err := os.ReadFile(filepath.Join(directory, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	return string(page)
}

// assertInOrder fails unless each of wants is in page once, after the one
// before it.
func assertInOrder(t *testing.T, page string, wants ...string) {
	t.Helper()
	previous := -1
	for _, want := range wants {
		at := strings.Index(page, want)
		if at <= previous {
			t.Errorf("%s is missing or out of order", want)
		}
		if strings.Count(page, want) > 1 {
			t.Errorf("%s is there more than once", want)
		}
		previous = at
	}
}

func TestAddonLoadsHtmxWithItsIntegrity(t *testing.T) {
	page := staticPage(t, htmx.Addon(), htmx.Addon())
	assertInOrder(t, page,
		"<script src=https://cdn.jsdelivr.net/npm/htmx.org@4.0.2/dist/htmx.min.js integrity=sha384-6NzMyCdh08UZ4b4M17SJJKQLdDijx4z2IqqKLKD0Q/PzCFQLpFuk3konY0WgqbTy crossorigin=anonymous></script>",
		"<script src=/public/js/",
	)
}

func TestAddonLoadsAnotherReleaseWithoutIntegrity(t *testing.T) {
	page := staticPage(t, htmx.Addon("4.0.1"), htmx.ExtensionAddon(htmx.ExtensionWebSocket))
	assertInOrder(t, page,
		"<script src=https://cdn.jsdelivr.net/npm/htmx.org@4.0.1/dist/htmx.min.js></script>",
		"<script src=https://cdn.jsdelivr.net/npm/htmx.org@4.0.1/dist/ext/hx-ws.min.js></script>",
	)
}

func TestExtensionAddonLoadsEachExtensionAfterHtmx(t *testing.T) {
	page := staticPage(t,
		htmx.ExtensionAddon(htmx.ExtensionWebSocket, "preload", htmx.ExtensionServerSentEvents, htmx.ExtensionPrompt),
		htmx.ExtensionAddon(htmx.ExtensionWebSocket),
	)
	assertInOrder(t, page,
		"htmx.org@4.0.2/dist/htmx.min.js",
		"<script src=https://cdn.jsdelivr.net/npm/htmx.org@4.0.2/dist/ext/hx-ws.min.js integrity=sha384-2tSPS3KRjSfVAfeezL83qT+eILsULmjCHck8f3M58TINQlXkjmyOGSPi6Dp3PT9w crossorigin=anonymous></script>",
		"<script src=https://cdn.jsdelivr.net/npm/htmx.org@4.0.2/dist/ext/hx-preload.min.js></script>",
		"<script src=https://cdn.jsdelivr.net/npm/htmx.org@4.0.2/dist/ext/hx-sse.min.js integrity=sha384-5zdqOOgEI+w1bvDhFjUeS1VYpPKkc1DFc4+WnvUe849JkM4u0s7JSeGpLon7/sRU crossorigin=anonymous></script>",
		"<script src=https://cdn.jsdelivr.net/npm/htmx.org@4.0.2/dist/ext/hx-prompt.min.js integrity=sha384-HQ8kNoMwuGC7vR4LyqsO6NKLVyUP5a79Apqq3dnb4zs63bAGF/ePkU31Uw6ncjd6 crossorigin=anonymous></script>",
		"<script src=/public/js/",
	)
}
