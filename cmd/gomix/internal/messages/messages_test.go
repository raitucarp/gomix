package messages

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/raitucarp/gomix/i18n"
)

// shop makes a module with a package and its catalog.
func shop(t *testing.T, english string) string {
	t.Helper()
	root := t.TempDir()
	directory := filepath.Join(root, "store")
	files := map[string]string{
		filepath.Join(root, "go.mod"):                   "module example.com/shop\n\ngo 1.26\n",
		filepath.Join(directory, "doc.go"):              "// Package store sells bread.\npackage store\n",
		filepath.Join(directory, "messages", "en.json"): english,
		filepath.Join(directory, "messages", "id.json"): `{"Close": "Tutup"}`,
	}
	for path, contents := range files {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return directory
}

func generate(t *testing.T, directory string) (string, error) {
	t.Helper()
	name, importPath, err := PackageOf(directory, "messages.go")
	if err != nil {
		t.Fatal(err)
	}
	settings := Settings{Package: name, ImportPath: importPath, Folder: "messages", Source: i18n.English, Name: "Messages"}
	catalog, err := Load(directory, settings)
	if err != nil {
		return "", err
	}
	written, err := Render(settings, catalog)
	return string(written), err
}

// Each message becomes a method taking its placeholders, typed, in the
// order they appear, and the file embeds and loads the catalog.
func TestRendersAMethodPerMessage(t *testing.T) {
	written, err := generate(t, shop(t, `{
		"Close": "Close",
		"PageOf": "Page {page:number} of {total:number}",
		"Greeting": "Hello, {name}",
		"FilesChosen": {"one": "{count:number} file chosen", "other": "{count:number} files chosen"},
		"Typed": "{type} and {range:number}"
	}`))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		Header,
		"package store",
		"//go:embed messages/*.json",
		`i18n.MustLoad("example.com/shop/store", messageFiles, "messages", "en")`,
		"var Messages messageSet",
		"func (messageSet) Close() i18n.Phrase",
		`func (messageSet) PageOf(page int, total int) i18n.Phrase {`,
		`return messageCatalog.Phrase("PageOf", i18n.Number("page", page), i18n.Number("total", total))`,
		`func (messageSet) Greeting(name string) i18n.Phrase`,
		"func (messageSet) FilesChosen(count int) i18n.Phrase",
		"// PageOf says \u201cPage {page} of {total}\u201d.",
		"func (messageSet) Typed(typeValue string, rangeValue int) i18n.Phrase",
		"func (messageSet) Templates() templateSet",
		"func (templateSet) FilesChosen() i18n.Template {",
		`return messageCatalog.Template("FilesChosen")`,
	} {
		if !strings.Contains(written, want) {
			t.Errorf("the file lacks %s:\n%s", want, written)
		}
	}
	if _, err := parser.ParseFile(token.NewFileSet(), "messages.go", written, 0); err != nil {
		t.Errorf("the file does not parse: %v", err)
	}
}

// A key that cannot name a method, or a broken catalog, stops the
// command before it writes anything.
func TestRefusesWhatCannotBeGenerated(t *testing.T) {
	for name, english := range map[string]string{
		"a lower-case key":      `{"close": "Close"}`,
		"a key with a space":    `{"Close it": "Close"}`,
		"a reserved name":       `{"Catalog": "Catalog"}`,
		"another reserved name": `{"Templates": "Templates"}`,
		"a broken message":      `{"Close": "Close {"}`,
	} {
		if _, err := generate(t, shop(t, english)); err == nil {
			t.Errorf("%s: generated", name)
		}
	}
}
