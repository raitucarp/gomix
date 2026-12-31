package gomix

import (
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// linkedAddresses lists the shared files a page links, in its order.
func linkedAddresses(body string) []string {
	var addresses []string
	for _, match := range regexp.MustCompile(`(?:href|src)="?(`+sharedAssetFolder+`[^"> ]+)`).FindAllStringSubmatch(body, -1) {
		addresses = append(addresses, match[1])
	}
	return addresses
}

// Pages share the files of the CSS and scripts they have in common, and
// keep only their own utility classes inline.
func TestPagesShareTheirStylesheetsAndScripts(t *testing.T) {
	app := newApplication(Web(
		JavaScripts("// Greets the reader.\nconsole.log( 'hello' );"),
		PageAt("/"),
		PageAt("/about"),
	))
	router := app.getMuxRouter()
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
