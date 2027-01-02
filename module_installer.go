package gomix

import (
	"fmt"
	"io/fs"
	"net/http"
)

// ModuleInstaller is what a Module installs through: the app's own
// options, and routes, middleware, assets and hooks of the module's own.
type ModuleInstaller struct {
	app    *Application
	module string
}

// Use applies params as if the app declared them: the options App takes,
// such as RestAPI, WebSocket or OnServerStart, and those Web takes, such
// as PageAt, Head or JavaScripts. An option of a page or an operation
// belongs inside the PageAt or the RestAPI that takes it, and panics here.
func (installer *ModuleInstaller) Use(params ...AppParam) {
	for _, param := range params {
		scope, apply := param(installer.app)
		switch scope {
		case AppScope, WebScope:
			apply()
		default:
			panic(fmt.Sprintf("gomix: module %s: Use takes what App or Web takes; put this option inside the PageAt, RestAPI, WebSocket or ServerSentEvents it belongs to", installer.module))
		}
	}
}

// Require installs modules first, unless the app has them already.
func (installer *ModuleInstaller) Require(modules ...Module) {
	for _, module := range modules {
		installer.app.installModule(module)
	}
}

// Route answers method requests at path with handler, beside the app's
// pages and operations.
func (installer *ModuleInstaller) Route(method Method, path LocationPath, handler http.Handler) {
	installer.app.addRoute(method, path, handler)
}

// Middleware wraps every request the app serves, as ServerMiddleware does.
func (installer *ModuleInstaller) Middleware(middleware ...Middleware) {
	installer.Use(ServerMiddleware(middleware...))
}

// Assets serves files, as Assets does.
func (installer *ModuleInstaller) Assets(files fs.FS) {
	installer.Use(Assets(files))
}

// OnServerStart runs hook as the server starts, as OnServerStart does.
func (installer *ModuleInstaller) OnServerStart(hook LifecycleHook) {
	installer.Use(OnServerStart(hook))
}

// OnServerShutdown runs hook as the server stops, as OnServerShutdown
// does.
func (installer *ModuleInstaller) OnServerShutdown(hook LifecycleHook) {
	installer.Use(OnServerShutdown(hook))
}

// Has is whether the app has a module, or an addon, called name.
func (installer *ModuleInstaller) Has(name string) bool {
	return installer.app.IsAddonActivated(name)
}
