package site

// webParameters are what pages need installed in the app, such as the
// Alpine data objects their live examples use.
var webParameters []AppParam

// RegisterWebParameters installs params in the web app that serves the
// site, alongside the routes: a page file calls it from init when its
// examples need something in every page, such as an Alpine data object.
func RegisterWebParameters(params ...AppParam) {
	webParameters = append(webParameters, params...)
}
