package gomix

import (
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
)

// generateFragments writes every fragment into the static site, so a page
// served from files can still load it. A fragment is written at its own
// path, or, when its path holds variables such as {id}, at the paths
// FragmentStaticGenerationPath lists; one with variables and no paths is
// left out. Each is requested the way htmx requests it, since a fragment
// answers nothing else.
func (app *Application) generateFragments(router http.Handler) {
	for _, fragment := range app.web.fragments {
		for _, address := range app.addressesIn(spokenLanguages(fragment.spoken, app.siteLanguages()), fragment.generatedPaths()) {
			request := httptest.NewRequest(http.MethodGet, address, nil)
			request.Header.Set("HX-Request", "true")
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)
			if response.Result().StatusCode != http.StatusOK {
				log.Printf("Failed to generate fragment: %s, Status Code: %d\n", address, response.Result().StatusCode)
				continue
			}
			app.writeGenerated(address, response.Body.Bytes())
		}
	}
}

// generatedPaths are the addresses the static site holds the fragment at.
func (fragment *Fragment) generatedPaths() []string {
	if len(fragment.staticGenerationPaths) > 0 {
		return fragment.staticGenerationPaths
	}
	if strings.Contains(string(fragment.path), "{") {
		return nil
	}
	return []string{string(fragment.path)}
}

// writeGenerated writes the body served at address into the static site:
// at the address itself when it names an .html file, otherwise as the
// index.html of a folder, so a static host serves it at the address.
func (app *Application) writeGenerated(address string, body []byte) {
	file := filepath.Join(app.static, address)
	if strings.HasSuffix(file, ".html") {
		if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
			log.Printf("Failed to create directory %s: %v\n", filepath.Dir(file), err)
			return
		}
	} else {
		if err := os.MkdirAll(file, 0755); err != nil {
			log.Printf("Failed to create directory %s: %v\n", file, err)
			return
		}
		file = filepath.Join(file, "index.html")
	}
	if err := os.WriteFile(file, body, 0644); err != nil {
		log.Printf("Failed to write file %s: %v\n", file, err)
		return
	}
	log.Printf("Generated: %s\n", file)
}

// FragmentStaticGenerationPath lists the addresses a fragment whose path
// holds variables is written at in a static site, as StaticGenerationPath
// does for a page.
func FragmentStaticGenerationPath(paths ...string) AppParam {
	return func(app *Application) (scope Scope, fn func(params ...any)) {
		return FragmentScope, func(params ...any) {
			if len(params) > 0 {
				if fragment, ok := params[0].(*Fragment); ok {
					fragment.staticGenerationPaths = append(fragment.staticGenerationPaths, paths...)
				}
			}
		}
	}
}
