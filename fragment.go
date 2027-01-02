package gomix

import (
	"fmt"
	"io"
	"log"
	"net/http"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/i18n"
	"github.com/raitucarp/gomix/internal/generatedname"
	"github.com/raitucarp/gomix/theme"
)

type FragmentPath string

type Fragment struct {
	path      FragmentPath
	component fragmentComponent
	// theme styles the components the fragment renders; it is the app's.
	theme *theme.Theme
	// staticGenerationPaths are the addresses a static site holds the
	// fragment at, for a path with variables.
	staticGenerationPaths []string

	// languages are the site's; language is the one this request's path
	// asks for.
	languages []i18n.Language
	// addressLanguages are the languages of the pages that name theirs.
	addressLanguages addressLanguages
	language         i18n.Language
	// spoken are the languages FragmentLanguages names.
	spoken []i18n.Language

	request  *http.Request
	response http.ResponseWriter
	handler  func(w http.ResponseWriter, req *http.Request)
	// middleware wraps the fragment's requests; see FragmentMiddleware.
	middleware []Middleware
}

type FragmentParam func(fragment *Fragment)
type fragmentComponent func(fragment *Fragment) components.IsComponent

// func (fragment *Fragment) Write() {
// 	io.WriteString(fragment.response, fragment.Render())
// }

// Render writes the fragment's markup, led by a style element with the
// styles it needs: those of the components it renders, in the page's cascade
// layers, the drawings it draws from the stylesheet, and its utility styles. The page it is swapped into has the layer
// order and the theme's variables already. Its names keep the numbers
// they were declared with, which the page's own names never take.
func (fragment *Fragment) Render() {
	io.WriteString(fragment.response, fragment.markup())
}

func (fragment *Fragment) markup() string {
	root := fragment.component(fragment)
	translate(root.Element().GetNode(), fragment.Language(), fragment.languages, fragment.addressLanguages)
	stylesheet := joinNonBlank([]string{
		components.PageStyles(fragment.theme, root.Element().GetNode()),
		drawFromStylesheet(root.Element().GetNode()),
		components.ExtractCSS(root),
	})
	if stylesheet == "" {
		rewriteDocument(fragment.request, root.Element().GetNode())
		return generatedname.Lasting(minifyPage(components.Render(root)))
	}
	written := element.Fragment(element.Style(stylesheet), root.Element())
	rewriteDocument(fragment.request, written.Element().GetNode())
	return generatedname.Lasting(minifyPage(components.Render(written)))
}

func (fragment *Fragment) Request() *http.Request {
	return fragment.request
}

func newFragment(path FragmentPath) *Fragment {
	fragment := &Fragment{path: path}
	fragment.handler = func(w http.ResponseWriter, req *http.Request) {
		if !fromHtmx(req) {
			w.WriteHeader(http.StatusNotFound)
			io.WriteString(w, "fragment can only requested by hx-request")
			return
		}

		log.Println(
			fmt.Sprintf("Fragment [%s]:", fragment.path),
			fmt.Sprintf("by %s#%s", req.Header.Get("HX-Trigger-Name"), req.Header.Get("HX-Trigger-Id")),
			fmt.Sprintf("for %s", req.Header.Get("Hx-Target")),
			fmt.Sprintf("from %s", req.Header.Get("Referer")),
		)

		// The registered *Fragment is shared across requests; render from a
		// per-request copy so concurrent requests never see each other's state.
		f := *fragment
		f.request = req
		f.response = w
		f.language = languageOf(req.URL.Path, fragment.languages)

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		f.Render()
	}

	return fragment
}

func FragmentComponent(component fragmentComponent) AppParam {
	return func(app *Application) (scope Scope, fn func(params ...any)) {
		return FragmentScope, func(params ...any) {
			if len(params) > 0 {
				if fragment, ok := params[0].(*Fragment); ok {
					fragment.component = component
				}
			}

		}
	}
}
