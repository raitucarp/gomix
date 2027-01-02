package gomix

import (
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/utility"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
)

type Application struct {
	name string
	port int
	host string

	static        string
	portSetByUser bool

	features []string
	addons   []string

	web *webPage
	// rest is the app's API; see RestAPI.
	rest restAPI
	// server carries the app's requests; see ServeWith.
	server Server
	// liveRoutes are the app's web sockets and event streams; see
	// WebSocket and ServerSentEvents.
	liveRoutes []liveRoute
	// group is what the group being declared gives its routes, and
	// declaring the scopes of the routes it takes; see OperationGroup.
	group     routeGroup
	declaring []Scope
	// layers wrap every request the app serves; see addLayer.
	layers []serverLayer
	// csrfExempt are the routes that skip CSRFProtection's check.
	csrfExempt []LocationPath
	// compression is what Compression is told, nil without it.
	compression *compressionSettings
	// logger is RequestLog's, and telemetry WithTelemetry's; see
	// logOf.
	logger    *slog.Logger
	telemetry Telemetry

	enableLogger bool
}

type LocationPath string
type AppParam func(app *Application) (scope Scope, fn func(params ...any))

// App configures the application from params and runs it: it generates a
// static site when Static is set, otherwise it starts the HTTP server.
func App(params ...AppParam) {
	newApplication(params...).run()
}

func newApplication(params ...AppParam) *Application {
	app := &Application{
		host: "0.0.0.0",
		port: 3000,
		web: &webPage{
			layout: components.Component(
				element.Body(
					element.Element(utility.Slot()),
				),
			),
			theme: theme.Default,
			pages: []*Page{},
		},
	}

	app.web.pages = append(app.web.pages, app.notFoundPage())

	for _, param := range params {
		scope, runFn := param(app)
		if scope == AppScope {
			runFn()
		}
	}

	return app
}

func (app *Application) run() {
	if app.static != "" && app.portSetByUser {
		log.Fatal("Conflict: Cannot use both Static generation and Port (Server) simultaneously. Please configure either Static() or Port().")
	}

	if app.static != "" {
		if len(app.rest.operations) > 0 {
			log.Println("The API is not part of a static build: it answers requests as they come.")
		}
		if len(app.liveRoutes) > 0 {
			log.Println("The web sockets and event streams are not part of a static build: they need a server.")
		}
		app.generateSSG()
	} else if app.port > 0 {
		app.serve()
	}
}

func Name(name string) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return AppScope, func(params ...any) {
			app.name = name
		}
	}
}

func Static(dir string) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return AppScope, func(params ...any) {
			app.static = dir
		}
	}
}

func Addons(addons ...AppParam) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return AppScope, func(params ...any) {
			for _, addon := range addons {
				scope, runFn := addon(app)
				if scope == AppScope {
					runFn()
				}
			}
		}
	}
}

func Features(features ...AppParam) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return AppScope, func(params ...any) {
			for _, feature := range features {
				scope, runFn := feature(app)
				if scope == AppScope {
					runFn()
				}
			}
		}
	}
}

func Web(features ...AppParam) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return AppScope, func(params ...any) {
			for _, fn := range features {
				scope, runFn := fn(app)
				if scope == WebScope {
					runFn()
				}
			}
		}
	}
}

func Port(port int) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return AppScope, func(params ...any) {
			app.port = port
			app.portSetByUser = true
		}
	}
}

func Logger() AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return AppScope, func(params ...any) {
			app.features = append(app.features, "logger")
		}
	}
}

// logOf is where the app writes what happens beside requests, such as a
// shutdown or a job that failed: RequestLog's logger, or slog's default.
func (app *Application) logOf() *slog.Logger {
	if app.logger != nil {
		return app.logger
	}
	return slog.Default()
}

func (app *Application) Apply(scope Scope, param AppParam) {
	paramScope, runFn := param(app)
	if scope == paramScope {
		runFn()
	}
}

func (app *Application) InstallAddon(addonName string) {
	log.Println("Install", addonName)
	app.addons = append(app.addons, addonName)
}

func (app *Application) IsAddonActivated(addonName string) bool {
	return slices.Contains(app.addons, addonName)
}

func (app *Application) defaultLayout() pageComponent {
	return func(page *Page) components.IsComponent { return app.web.layout }
}

// flattenPages resolves the page tree into a flat list, applying inherited
// titles, layouts, assets and themes. Resolution mutates the pages, so it runs
// once and the result is reused by the router and the static generator.
func (app *Application) flattenPages() []*Page {
	if app.web.flattenedPages == nil {
		app.web.flattenedPages = app.resolvePages()
	}
	return app.web.flattenedPages
}

func (app *Application) resolvePages() (pages []*Page) {
	for _, p := range app.web.pages {
		p.flattened = true

		p.applyTitle(app.web.title, nil, app.web.titleTemplate)

		layouts := []pageComponent{}
		layouts = append(layouts, app.defaultLayout())
		if p.layout != nil {
			layouts = append(layouts, p.layout)
		}
		layouts = append(layouts, p.component)

		p.addLayouts(layouts...)
		p.headElements = append(append([]element.IsHeadElement{}, app.web.headElements...), p.headElements...)
		p.inheritDescription(app.web.description)
		p.addStylesheets(app.web.stylesheets...)
		p.addResetStylesheets(app.web.resetStylesheets...)
		p.addScripts(app.web.scripts...)
		p.css = app.web.css + p.css
		if p.theme == nil {
			p.theme = app.web.theme
		}

		pages = append(pages, p)
		if len(p.children) > 0 {
			pages = append(pages, p.flattenPages()...)
		}
	}
	for _, p := range pages {
		app.describeForSearch(p)
	}
	app.web.addressLanguages = siteAddressLanguages(pages, app.web.fragments, app.siteLanguages())
	for _, p := range pages {
		p.addressLanguages = app.web.addressLanguages
	}
	return
}

func (app *Application) notFoundPage() *Page {
	notFoundPage := newPage("/404")
	notFoundPage.kind = pageNotFound
	notFoundPage.title = "404 Page Not Found"
	notFoundPage.component = notFoundPageComponent
	return notFoundPage
}

func (app *Application) favicon(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "image/x-icon")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte{})
}

func (app *Application) generateSSG() {
	log.Printf("Generating static site to directory: %s\n", app.static)

	err := os.MkdirAll(app.static, 0755)
	if err != nil {
		log.Fatalf("Failed to create static directory: %v", err)
	}

	// Pages are written after the assets, so a page wins over a file at
	// the same path, as it does when the app serves them.
	if err := app.copyAssets(app.static); err != nil {
		log.Printf("Failed to copy assets: %v\n", err)
	}

	r := app.handler()
	allPages := app.flattenPages()

	for _, page := range allPages {
		if page.kind == pageNormal {
			pathsToGenerate := []string{string(page.path)}
			if len(page.staticGenerationPaths) > 0 {
				pathsToGenerate = page.staticGenerationPaths
			}

			for _, pathStr := range app.pageAddresses(page, pathsToGenerate) {
				req := httptest.NewRequest("GET", pathStr, nil)
				w := httptest.NewRecorder()

				r.ServeHTTP(w, req)

				if w.Result().StatusCode == http.StatusOK {
					app.writeGenerated(pathStr, w.Body.Bytes())
				} else {
					log.Printf("Failed to generate path: %s, Status Code: %d\n", pathStr, w.Result().StatusCode)
				}
			}
		}
	}

	app.generateFragments(r)
	app.writeFiles()

	// generate 404
	req := httptest.NewRequest("GET", "/404", nil)
	w := httptest.NewRecorder()

	for _, page := range allPages {
		if page.kind == pageNotFound {
			r.ServeHTTP(w, req)
			if w.Result().StatusCode == http.StatusNotFound {
				dirPath := filepath.Join(app.static, "404.html")
				err := os.WriteFile(dirPath, w.Body.Bytes(), 0644)
				if err != nil {
					log.Printf("Failed to write file %s: %v\n", dirPath, err)
				} else {
					log.Printf("Generated: %s\n", dirPath)
				}
			}
			break
		}
	}

	writeSharedAssets(app.static)
	if app.compression != nil {
		precompressStatic(app.static, *app.compression)
	}

	log.Println("Static site generation completed.")
}

func (app *Application) serve() {
	handler := app.handler()

	logString := fmt.Sprintf("Server %s listening on %d", app.name, app.port)

	srv := &http.Server{
		Handler:      handler,
		Addr:         fmt.Sprintf("%s:%d", app.host, app.port),
		WriteTimeout: 15 * time.Second,
		ReadTimeout:  15 * time.Second,
	}

	log.Println(logString)
	log.Fatal(srv.ListenAndServe())
}
