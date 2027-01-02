package gomix

import (
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/styles"
)

// linkedAddresses lists the shared files a page links, in its order.
func linkedAddresses(body string) []string {
	var addresses []string
	for _, match := range regexp.MustCompile(`(?:href|src)="?(`+sharedAssetFolder+`[^"> ]+)`).FindAllStringSubmatch(body, -1) {
		addresses = append(addresses, match[1])
	}
	return addresses
}

// Pages share the files of the CSS and scripts they have in common.
func TestPagesShareTheirStylesheetsAndScripts(t *testing.T) {
	app := newApplication(Web(
		JavaScripts("// Greets the reader.\nconsole.log( 'hello' );"),
		PageAt("/"),
		PageAt("/about"),
	))
	router := app.handler()
	home := get(t, router, "/").Body.String()
	about := get(t, router, "/about").Body.String()

	homeFiles, aboutFiles := linkedAddresses(home), linkedAddresses(about)
	if len(homeFiles) < 2 || strings.Join(homeFiles, " ") != strings.Join(aboutFiles, " ") {
		t.Fatalf("pages link %v and %v, want the same shared files", homeFiles, aboutFiles)
	}
	if strings.Contains(home, "console.log") || strings.Contains(home, "@layer gomix.reset") {
		t.Errorf("a shared script or stylesheet is still inline:\n%s", home)
	}

	for _, address := range homeFiles {
		response := get(t, router, address)
		if response.Code != http.StatusOK {
			t.Fatalf("%s: status %d", address, response.Code)
		}
		if got := response.Header().Get("Cache-Control"); got != sharedAssetCache {
			t.Errorf("%s: Cache-Control %q", address, got)
		}
		if strings.HasSuffix(address, ".js") {
			if got := response.Body.String(); got != `console.log("hello")` {
				t.Errorf("%s is not minified: %q", address, got)
			}
			if got := response.Header().Get("Content-Type"); !strings.HasPrefix(got, scriptAsset.mediaType) {
				t.Errorf("%s: Content-Type %q", address, got)
			}
		}
	}
}

// A shared file's address names its contents: the same CSS has one
// address, and other CSS another.
func TestASharedFileIsNamedForItsContents(t *testing.T) {
	first := share(stylesheetAsset, "p { color : red }")
	again := share(stylesheetAsset, "p{color:red}")
	other := share(stylesheetAsset, "p{color:blue}")
	if first != again || first == other {
		t.Errorf("addresses %s, %s and %s", first, again, other)
	}
	if !regexp.MustCompile(`^/public/css/[0-9a-f]{12}\.css$`).MatchString(first) {
		t.Errorf("stylesheet address %s", first)
	}
	if script := share(scriptAsset, "let shared = 1"); !regexp.MustCompile(`^/public/js/[0-9a-f]{12}\.js$`).MatchString(script) {
		t.Errorf("script address %s", script)
	}
}

// A static build writes every shared file a page links.
func TestStaticBuildWritesSharedFiles(t *testing.T) {
	address := share(scriptAsset, "let written = true")
	directory := t.TempDir()
	writeSharedAssets(directory)
	contents, err := os.ReadFile(filepath.Join(directory, filepath.FromSlash(address)))
	if err != nil {
		t.Fatal(err)
	}
	if string(contents) != "let written=!0" {
		t.Errorf("%s holds %q", address, contents)
	}
}

// framedPage is a page whose frame, a header, is styled alike on every
// page, and whose main content is styled with colour.
func framedPage(colour string) AppParam {
	return PageComponent(func(page *Page) components.IsComponent {
		return element.Div(
			element.Header(element.P(element.Text("gomix")).Element().Style(styles.CSSProperty("font-weight", "700"))),
			element.Main(element.P(element.Text("Hello")).Element().Style(styles.CSSProperty("color", colour))),
		)
	})
}

// A page links its own utility classes rather than writing them inline:
// the frame's in one file, which pages with the same frame share, and the
// main content's in another.
func TestPagesLinkTheirOwnStylesheets(t *testing.T) {
	app := newApplication(Web(
		PageAt("/", framedPage("teal")),
		PageAt("/about", framedPage("navy")),
	))
	router := app.handler()
	home := get(t, router, "/").Body.String()
	about := get(t, router, "/about").Body.String()
	if strings.Contains(home, "<style") {
		t.Errorf("a page writes its CSS inline:\n%s", home)
	}

	contentsOf := func(address string) string {
		sharedAssets.RLock()
		defer sharedAssets.RUnlock()
		return string(sharedAssets.byAddress[address].contents)
	}
	find := func(addresses []string, declaration string) string {
		for _, address := range addresses {
			if strings.Contains(contentsOf(address), declaration) {
				return address
			}
		}
		t.Fatalf("no file of %v holds %s", addresses, declaration)
		return ""
	}
	homeFiles, aboutFiles := linkedAddresses(home), linkedAddresses(about)
	homeFrame, aboutFrame := find(homeFiles, "font-weight:700"), find(aboutFiles, "font-weight:700")
	if homeFrame != aboutFrame {
		t.Errorf("the pages link the frame's classes from %s and %s, want one file", homeFrame, aboutFrame)
	}
	homeContent, aboutContent := find(homeFiles, "color:teal"), find(aboutFiles, "color:navy")
	if homeContent == homeFrame || homeContent == aboutContent || strings.Contains(contentsOf(homeFrame), "color:") {
		t.Errorf("the main content's classes are not in a file of their own: %v, %v", homeFiles, aboutFiles)
	}
}
