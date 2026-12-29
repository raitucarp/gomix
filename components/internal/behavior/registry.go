package behavior

import (
	"embed"
	"io/fs"
	"maps"
	"slices"
	"strings"

	"github.com/tdewolff/minify/v2"
	"github.com/tdewolff/minify/v2/js"
)

//go:embed scripts
var scripts embed.FS

// componentScripts are the scripts components registered, by component.
var componentScripts = map[string]fs.FS{}

// RegisterScripts adds a component's own behaviour scripts (every .js file
// in files) to the bundle. A component package calls it from init with its
// embedded scripts, so adding a component never edits a shared list.
func RegisterScripts(component string, files fs.FS) {
	componentScripts[component] = files
}

// Script returns every behaviour script, the shared ones first and then
// each component's in name order, bundled and minified. It must run before
// Alpine starts. It fails if a script is not valid JavaScript.
func Script() (string, error) {
	all := []fs.FS{scripts}
	for _, component := range slices.Sorted(maps.Keys(componentScripts)) {
		all = append(all, componentScripts[component])
	}
	return bundle(all...)
}

func bundle(sources ...fs.FS) (string, error) {
	var b strings.Builder
	for _, files := range sources {
		err := fs.WalkDir(files, ".", func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".js") {
				return err
			}
			content, err := fs.ReadFile(files, path)
			b.Write(content)
			b.WriteByte('\n')
			return err
		})
		if err != nil {
			return "", err
		}
	}

	m := minify.New()
	m.AddFunc("application/javascript", js.Minify)
	return m.String("application/javascript", b.String())
}
