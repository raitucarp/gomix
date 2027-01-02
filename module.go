package gomix

// Module is an addon shipped as one unit: the pages, operations, routes,
// assets, scripts, middleware and lifecycle hooks it brings, installed
// together and once, however many times the app or other modules ask for
// it. Its components need no installing: a page that draws them brings
// their styles and scripts.
//
//	type comments struct{ store CommentStore }
//
//	func (comments) ModuleName() string { return "comments" }
//
//	func (module comments) Install(installer *ModuleInstaller) {
//		installer.Require(htmx.Module())
//		installer.Use(RestAPI(Post(commentsRoute, module.add)), Assets(commentAssets))
//		installer.OnServerShutdown(module.store.Close)
//	}
//
//	App(Modules(comments{store: store}), Web(...))
type Module interface {
	// ModuleName names the module, unique in the app.
	ModuleName() string
	// Install adds what the module brings, through installer.
	Install(installer *ModuleInstaller)
}

// NewModule is a module called name that install sets up, for a module
// with nothing to keep:
//
//	var Shortcuts = NewModule("shortcuts", func(installer *ModuleInstaller) {
//		installer.Use(JavaScripts(shortcutsScript))
//	})
func NewModule(name string, install func(installer *ModuleInstaller)) Module {
	return functionModule{name: name, install: install}
}

// functionModule is a module made of a name and a function.
type functionModule struct {
	name    string
	install func(installer *ModuleInstaller)
}

func (module functionModule) ModuleName() string { return module.name }

func (module functionModule) Install(installer *ModuleInstaller) { module.install(installer) }

// Modules installs modules, each once, after the modules each requires.
func Modules(modules ...Module) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return AppScope, func(...any) {
			for _, module := range modules {
				app.installModule(module)
			}
		}
	}
}

// installModule installs module unless the app has it already.
func (app *Application) installModule(module Module) {
	if app.IsAddonActivated(module.ModuleName()) {
		return
	}
	app.InstallAddon(module.ModuleName())
	module.Install(&ModuleInstaller{app: app, module: module.ModuleName()})
}
