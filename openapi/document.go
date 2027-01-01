// Package openapi is the typed model of an OpenAPI 3.1 document: an API's
// operations, what each takes and what each answers, with its schemas in
// JSON Schema 2020-12. gomix builds one from an app's RestAPI, and the
// api_reference component draws one as a page.
package openapi

// Version is the version of OpenAPI the documents are written in.
const Version = "3.1.0"

// Document describes an API.
type Document struct {
	OpenAPI    string               `json:"openapi"`
	Info       Info                 `json:"info"`
	Paths      map[string]*PathItem `json:"paths"`
	Components *Components          `json:"components,omitempty"`
	Tags       []Tag                `json:"tags,omitempty"`
}

// Info names the API and its version.
type Info struct {
	Title       string `json:"title"`
	Version     string `json:"version"`
	Description string `json:"description,omitempty"`
}

// Tag names a group of operations.
type Tag struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

// PathItem is the operations at one path, one for each method.
type PathItem struct {
	Get    *Operation `json:"get,omitempty"`
	Put    *Operation `json:"put,omitempty"`
	Post   *Operation `json:"post,omitempty"`
	Delete *Operation `json:"delete,omitempty"`
	Patch  *Operation `json:"patch,omitempty"`
}

// Operations are the path's operations with their methods, in the order
// OpenAPI lists them.
func (item *PathItem) Operations() []MethodOperation {
	var operations []MethodOperation
	for _, candidate := range []MethodOperation{
		{"GET", item.Get}, {"POST", item.Post}, {"PUT", item.Put},
		{"PATCH", item.Patch}, {"DELETE", item.Delete},
	} {
		if candidate.Operation != nil {
			operations = append(operations, candidate)
		}
	}
	return operations
}

// MethodOperation is an operation and the method it answers.
type MethodOperation struct {
	Method    string
	Operation *Operation
}

// Operation is a method at a path: what it is for, what it takes and what
// it answers.
type Operation struct {
	OperationID string               `json:"operationId,omitempty"`
	Summary     string               `json:"summary,omitempty"`
	Description string               `json:"description,omitempty"`
	Tags        []string             `json:"tags,omitempty"`
	Parameters  []Parameter          `json:"parameters,omitempty"`
	RequestBody *RequestBody         `json:"requestBody,omitempty"`
	Responses   map[string]*Response `json:"responses"`
	Deprecated  bool                 `json:"deprecated,omitempty"`
}

// ParameterPlace says where a parameter is: in the path or the query
// string.
type ParameterPlace string

// The places of parameters.
const (
	InPath  ParameterPlace = "path"
	InQuery ParameterPlace = "query"
)

// Parameter is a variable of an operation's address.
type Parameter struct {
	Name     string         `json:"name"`
	In       ParameterPlace `json:"in"`
	Required bool           `json:"required,omitempty"`
	Schema   *Schema        `json:"schema"`
}

// RequestBody is what an operation takes, in each media type it reads.
type RequestBody struct {
	Required bool                  `json:"required,omitempty"`
	Content  map[string]*MediaType `json:"content"`
}

// Response is one answer of an operation, in each media type it writes.
type Response struct {
	Description string                `json:"description"`
	Content     map[string]*MediaType `json:"content,omitempty"`
}

// MediaType is a body in one media type.
type MediaType struct {
	Schema *Schema `json:"schema"`
}

// Components holds the schemas the document refers to by name.
type Components struct {
	Schemas map[string]*Schema `json:"schemas,omitempty"`
}
