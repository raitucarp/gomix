package gomix

import (
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

func testAssets() fstest.MapFS {
	return fstest.MapFS{
		"favicon.ico":      {Data: []byte("icon")},
		"CNAME":            {Data: []byte("example.test\n")},
		"images/logo.svg":  {Data: []byte("<svg></svg>")},
		"fonts/body.woff2": {Data: []byte("font")},
		"about/index.html": {Data: []byte("asset page")},
	}
}

func homePage(page *Page) components.IsComponent { return element.Text("home") }

func TestWeb_AssetsAreServed(t *testing.T) {
	app := newApplication(Web(
		Assets(testAssets()),
		Assets(fstest.MapFS{"CNAME": {Data: []byte("later.test\n")}}),
		PageAt("/", PageComponent(homePage)),
	))
	router := app.getMuxRouter()

	for path, want := range map[string]string{
		"/favicon.ico":      "icon",
		"/CNAME":            "example.test\n",
		"/images/logo.svg":  "<svg></svg>",
		"/fonts/body.woff2": "font",
	} {
		response := get(t, router, path)
		if response.Code != http.StatusOK || response.Body.String() != want {
			t.Errorf("%s: got %d %q, want %q", path, response.Code, response.Body.String(), want)
		}
	}
	if contentType := get(t, router, "/images/logo.svg").Header().Get("Content-Type"); contentType != "image/svg+xml" {
		t.Errorf("content type of the svg: %q", contentType)
	}
	if response := get(t, router, "/images/missing.png"); response.Code != http.StatusNotFound {
		t.Errorf("missing asset: status %d", response.Code)
	}
}

func TestApp_StaticGenerationCopiesAssets(t *testing.T) {
	directory := t.TempDir()
	app := newApplication(
		Static(directory),
		Web(
			Assets(testAssets()),
			PageAt("/", PageComponent(homePage)),
			PageAt("/about", PageComponent(homePage)),
		),
	)

	app.generateSSG()

	for name, want := range map[string]string{
		"favicon.ico":      "icon",
		"CNAME":            "example.test\n",
		"images/logo.svg":  "<svg></svg>",
		"fonts/body.woff2": "font",
	} {
		if got := readFile(t, filepath.Join(directory, filepath.FromSlash(name))); got != want {
			t.Errorf("%s: got %q, want %q", name, got, want)
		}
	}
	if about := readFile(t, filepath.Join(directory, "about", "index.html")); about == "asset page" {
		t.Errorf("an asset replaced the page at the same path")
	}
	if _, err := os.Stat(filepath.Join(directory, "index.html")); err != nil {
		t.Errorf("index.html not generated: %v", err)
	}
}
