package gomix

import (
	"net/http"
	"strings"
)

// routeWeb routes the app's pages, fragments, generated files and assets
// into server, and answers every other request with the not-found page.
// What is declared first wins a path: a page over a file there, and an
// earlier Assets over a later one.
func (app *Application) routeWeb(server Server) {
	routes := webRoutes{server: server, taken: map[string]bool{}}
	languages := app.siteLanguages()
	notFound := http.NotFoundHandler()
	var pagePaths []string

	for _, page := range app.flattenPages() {
		switch page.kind {
		case pageNotFound:
			notFound = http.HandlerFunc(page.handler)
		case pageNormal:
			for _, language := range page.SpokenLanguages() {
				path := languagePath(language, languages, string(page.path))
				if routes.add(MethodAny, path, wrapMiddleware(page.middleware, http.HandlerFunc(page.handler))) {
					pagePaths = append(pagePaths, path)
				}
			}
		}
	}

	for _, file := range app.web.files {
		routes.add(MethodGet, string(file.address), http.HandlerFunc(file.handler))
	}

	for _, fragment := range app.web.fragments {
		if fragment.theme == nil {
			fragment.theme = app.web.theme
		}
		fragment.languages = languages
		fragment.addressLanguages = app.web.addressLanguages
		for _, language := range spokenLanguages(fragment.spoken, languages) {
			routes.add(MethodAny, languagePath(language, languages, string(fragment.path)), wrapMiddleware(fragment.middleware, http.HandlerFunc(fragment.handler)))
		}
	}

	routes.add(MethodGet, sharedAssetFolder+"{name:.+}", http.HandlerFunc(serveSharedAsset))
	app.routeAssets(routes.add)
	routes.add(MethodGet, "/favicon.ico", http.HandlerFunc(app.favicon))

	// A page answers at the other form of its path too, with or without
	// its trailing slash, by sending the browser to the form it declared.
	for _, path := range pagePaths {
		if other, has := otherSlashForm(path); has {
			routes.add(MethodAny, other, http.HandlerFunc(redirectToOtherSlashForm))
		}
	}

	server.Otherwise(notFound)
}

// webRoutes routes into a server, each path once.
type webRoutes struct {
	server Server
	// taken are the paths routed, by shape, so /posts/{slug} and
	// /posts/{id} count as one.
	taken map[string]bool
}

// add routes handler at path unless a path of its shape is routed
// already, and tells whether it did.
func (routes webRoutes) add(method Method, path string, handler http.Handler) bool {
	shape := routeShape(path)
	if routes.taken[shape] {
		return false
	}
	routes.taken[shape] = true
	routes.server.Handle(method, LocationPath(path), handler)
	return true
}

// routeShape is path with each variable written as {}, so paths that
// match the same requests have the same shape.
func routeShape(path string) string {
	variables, err := pathVariables(path)
	if err != nil {
		return path
	}
	var shape strings.Builder
	last := 0
	for _, variable := range variables {
		shape.WriteString(path[last:variable.start])
		shape.WriteString("{}")
		last = variable.end
	}
	shape.WriteString(path[last:])
	return shape.String()
}

// otherSlashForm is path with its trailing slash taken off, or with one
// added. The root and a path whose last variable takes the rest of it
// have no other form.
func otherSlashForm(path string) (string, bool) {
	if path == "/" {
		return "", false
	}
	if strings.HasSuffix(path, "/") {
		return strings.TrimSuffix(path, "/"), true
	}
	variables, err := pathVariables(path)
	if err != nil {
		return "", false
	}
	if count := len(variables); count > 0 && variables[count-1].end == len(path) {
		_, expression, _ := strings.Cut(path[variables[count-1].start+1:variables[count-1].end-1], ":")
		if expression == ".+" || expression == ".*" {
			return "", false
		}
	}
	return path + "/", true
}

// redirectToOtherSlashForm sends the browser to the request's path with
// its trailing slash taken off, or with one added: permanently, and
// keeping the method for any but GET and HEAD.
func redirectToOtherSlashForm(writer http.ResponseWriter, request *http.Request) {
	target, _ := otherSlashForm(request.URL.Path)
	if request.URL.RawQuery != "" {
		target += "?" + request.URL.RawQuery
	}
	status := http.StatusPermanentRedirect
	if request.Method == http.MethodGet || request.Method == http.MethodHead {
		status = http.StatusMovedPermanently
	}
	http.Redirect(writer, request, target, status)
}
