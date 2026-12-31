package behavior

import (
	"io/fs"
	"maps"
	"slices"
	"strings"
	"sync"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/minify/v2"
	"github.com/tdewolff/minify/v2/css"
	"golang.org/x/net/html"
)

// componentAnimations are the animation stylesheets components registered,
// minified, by component.
var componentAnimations = struct {
	sync.RWMutex
	css map[string]string
}{css: map[string]string{}}

func init() {
	components.RegisterPageStylesheets(animationStyles)
}

// RegisterAnimations adds a component's animations: every .css file in
// files, holding the @keyframes the component uses and the rules that run
// them on its parts, which style utilities cannot express. A page gets
// them, in the recipes layer, only when it renders the component, that is
// an element whose data-scope is component. A component package calls it
// from init with its embedded files. It panics if a file cannot be read or
// minified.
func RegisterAnimations(component string, files fs.FS) {
	var source strings.Builder
	err := fs.WalkDir(files, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".css") {
			return err
		}
		content, err := fs.ReadFile(files, path)
		source.Write(content)
		source.WriteByte('\n')
		return err
	})
	if err != nil {
		panic("gomix: animations of " + component + ": " + err.Error())
	}
	minifier := minify.New()
	minifier.AddFunc("text/css", css.Minify)
	minified, err := minifier.String("text/css", source.String())
	if err != nil {
		panic("gomix: animations of " + component + ": " + err.Error())
	}

	componentAnimations.Lock()
	defer componentAnimations.Unlock()
	componentAnimations.css[component] = minified
}

// animationStyles returns the animations of the components a page
// renders, a stylesheet for each in the recipes layer, which every page
// rendering the component shares.
func animationStyles(_ *theme.Theme, root *html.Node) []string {
	componentAnimations.RLock()
	defer componentAnimations.RUnlock()
	if len(componentAnimations.css) == 0 {
		return nil
	}

	rendered := map[string]bool{}
	scopes(root, rendered)
	var stylesheets []string
	for _, component := range slices.Sorted(maps.Keys(componentAnimations.css)) {
		if rendered[component] {
			stylesheets = append(stylesheets, "@layer "+components.LayerRecipes+"{"+componentAnimations.css[component]+"}")
		}
	}
	return stylesheets
}

// scopes records the data-scope of node and of every element below it.
func scopes(node *html.Node, found map[string]bool) {
	if node.Type == html.ElementNode {
		for _, attribute := range node.Attr {
			if attribute.Key == "data-scope" {
				found[attribute.Val] = true
			}
		}
	}
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		scopes(child, found)
	}
}
