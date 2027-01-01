// Package api_reference draws an API's OpenAPI document as a page: a list
// of its operations, each with its method, path, parameters, body and
// answers, grouped by tag, and the schemas they refer to, linked from
// every type that names one.
//
// PageAt adds a page that draws the app's own RestAPI, rendered on the
// server in the page's language, so the reference is always the API as it
// is:
//
//	App(
//		Web(ApiReferencePageAt("/api/reference")),
//		RestAPI(OpenAPIAt("/api/openapi.json"), Get(BookRoute, showBook)),
//	)
//
// Root draws any document, such as one read from a file.
package api_reference

//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
