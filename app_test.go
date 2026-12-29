package gomix

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/typography"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/theme/presets/openprops"
)

func get(t *testing.T, h http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
	return w
}

func TestPage_ConcurrentRequestsAreIsolated(t *testing.T) {
	app := newApplication(Web(
		PageAt("/greet/{name}",
			PageTitle("Hello {name}"),
			PageComponent(func(page *Page) components.IsComponent {
				return typography.Text("name=" + page.Request().PathValue("name"))
			}),
		),
	))
	router := app.getMuxRouter()

	const n = 64
	var wg sync.WaitGroup
	errs := make(chan string, n)
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			name := fmt.Sprintf("user%d", i)
			w := get(t, router, "/greet/"+name)
			body := w.Body.String()
			if !strings.Contains(body, "<title>Hello "+name+"</title>") {
				errs <- name + ": response carries another request's title"
			}
			if !regexp.MustCompile(`name=` + name + `($|[^0-9])`).MatchString(body) {
				errs <- name + ": response carries another request's path value"
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
}

func TestPage_NotFoundReturns404(t *testing.T) {
	router := newApplication().getMuxRouter()

	w := get(t, router, "/does-not-exist")

	if w.Code != http.StatusNotFound {
		t.Errorf("status: expected %d, actual %d", http.StatusNotFound, w.Code)
	}
	if ct := w.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
		t.Errorf("content type: expected text/html, actual %q", ct)
	}
}

func TestApp_FlattenPagesIsIdempotent(t *testing.T) {
	app := newApplication(Web(
		TitleTemplate("{title} | Site"),
		PageAt("/", PageTitle("Home")),
	))

	app.flattenPages()
	router := app.getMuxRouter() // flattens again internally

	body := get(t, router, "/").Body.String()
	if !strings.Contains(body, "<title>Home | Site</title>") {
		t.Errorf("expected title template applied once, got %q", body)
	}
}

func TestWeb_AssetsKeepDeclarationOrderWithoutDuplicates(t *testing.T) {
	app := newApplication(Web(
		Scripts("https://cdn.test/plugin.js", "https://cdn.test/core.js"),
		Scripts("https://cdn.test/plugin.js"),
		Stylesheets("https://cdn.test/z.css", "https://cdn.test/a.css", "https://cdn.test/z.css"),
		PageAt("/"),
	))

	body := get(t, app.getMuxRouter(), "/").Body.String()

	assertOrderedOnce(t, body, "https://cdn.test/plugin.js", "https://cdn.test/core.js")
	assertOrderedOnce(t, body, "https://cdn.test/z.css", "https://cdn.test/a.css")
}

func TestWeb_StyleGlobalAppends(t *testing.T) {
	app := newApplication(Web(
		StyleGlobal(CSS{"[x-cloak]": Style(styles.Hidden())}),
		StyleGlobal(CSS{"html": Style(styles.TextWhite())}),
	))

	if !strings.Contains(app.web.css, "[x-cloak]") {
		t.Errorf("first StyleGlobal rule was overwritten: %q", app.web.css)
	}
	if !strings.Contains(app.web.css, "html") {
		t.Errorf("second StyleGlobal rule missing: %q", app.web.css)
	}
}

func TestApp_StaticGenerationHasNoDuplicates(t *testing.T) {
	dir := t.TempDir()
	app := newApplication(
		Static(dir),
		Web(
			TitleTemplate("{title} | Site"),
			Scripts("https://cdn.test/plugin.js", "https://cdn.test/core.js"),
			PageAt("/", PageTitle("Home")),
			PageAt("/docs/{slug}",
				PageTitle("{slug}"),
				StaticGenerationPath("/docs/intro"),
			),
		),
	)

	app.generateSSG()

	index := readFile(t, filepath.Join(dir, "index.html"))
	if strings.Count(index, "<title>") != 1 || !strings.Contains(index, "<title>Home | Site</title>") {
		t.Errorf("index title: got %q", index)
	}
	assertOrderedOnce(t, index, "https://cdn.test/plugin.js", "https://cdn.test/core.js")

	intro := readFile(t, filepath.Join(dir, "docs", "intro", "index.html"))
	if !strings.Contains(intro, "<title>intro | Site</title>") {
		t.Errorf("parameterized page title: got %q", intro)
	}

	if _, err := os.Stat(filepath.Join(dir, "404.html")); err != nil {
		t.Errorf("404.html not generated: %v", err)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// assertOrderedOnce checks that each item occurs exactly once in body and
// that they appear in the given order.
func assertOrderedOnce(t *testing.T, body string, items ...string) {
	t.Helper()
	last := -1
	for _, item := range items {
		if c := strings.Count(body, item); c != 1 {
			t.Errorf("%s: expected 1 occurrence, got %d", item, c)
			continue
		}
		idx := strings.Index(body, item)
		if idx < last {
			t.Errorf("%s: out of declaration order", item)
		}
		last = idx
	}
}

func TestWeb_OpenPropsThemeRenders(t *testing.T) {
	app := newApplication(Web(
		Theme(openprops.Theme()),
		PageAt("/"),
	))

	body := get(t, app.getMuxRouter(), "/").Body.String()

	for _, want := range []string{"--gray-5:", "@keyframes fade-in", "prefers-color-scheme:dark", "@supports"} {
		if !strings.Contains(body, want) {
			t.Errorf("rendered page missing %q", want)
		}
	}
}
