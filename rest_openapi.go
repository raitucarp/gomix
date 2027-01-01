package gomix

import (
	"encoding/json"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/raitucarp/gomix/openapi"
)

// APITitle names the API in its OpenAPI document. Left out, it is the app's
// Name.
func APITitle(title string) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return RestScope, func(...any) { app.rest.info.Title = title }
	}
}

// APIVersion is the version of the API in its OpenAPI document, such as
// 1.2.0. Left out, it is 1.0.0.
func APIVersion(version string) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return RestScope, func(...any) { app.rest.info.Version = version }
	}
}

// APIDescription says what the API is for, in its OpenAPI document.
func APIDescription(description string) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return RestScope, func(...any) { app.rest.info.Description = description }
	}
}

// OpenAPIAt serves the API's OpenAPI 3.1 document at address, in JSON, and
// a static build writes it there, for tools that generate clients, tests
// or documentation.
//
//	RestAPI(OpenAPIAt("/api/openapi.json"), ...)
func OpenAPIAt(address LocationPath) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return RestScope, func(...any) {
			app.web.files = append(app.web.files, generatedFile{
				address:   address,
				mediaType: string(MediaTypeJSON),
				contents: func() ([]byte, error) {
					return json.MarshalIndent(app.OpenAPIDocument(), "", "  ")
				},
			})
		}
	}
}

// OpenAPIDocumentOf describes the API of an app of params without running
// it, to write the document to a file or draw it on a page:
//
//	document := OpenAPIDocumentOf(RestAPI(Get(BookRoute, showBook)))
func OpenAPIDocumentOf(params ...AppParam) *openapi.Document {
	return newApplication(params...).OpenAPIDocument()
}

// OpenAPIDocument describes the app's API in OpenAPI 3.1: each operation's
// address, body and answers, read from its handler's types, and the
// problems it may report.
func (app *Application) OpenAPIDocument() *openapi.Document {
	api := &app.rest
	info := api.info
	if info.Title == "" {
		info.Title = app.name
	}
	if info.Title == "" {
		info.Title = "API"
	}
	if info.Version == "" {
		info.Version = "1.0.0"
	}
	builder := newSchemaBuilder()
	document := &openapi.Document{OpenAPI: openapi.Version, Info: info, Paths: map[string]*openapi.PathItem{}}
	var tags []string
	for _, declared := range api.operations {
		path := openAPIPath(declared.path)
		item := document.Paths[path]
		if item == nil {
			item = &openapi.PathItem{}
			document.Paths[path] = item
		}
		described := declared.describe(builder, api.bodyFormats())
		switch declared.method {
		case MethodGet:
			item.Get = described
		case MethodPost:
			item.Post = described
		case MethodPut:
			item.Put = described
		case MethodPatch:
			item.Patch = described
		case MethodDelete:
			item.Delete = described
		}
		for _, tag := range declared.tags {
			if !slices.Contains(tags, tag) {
				tags = append(tags, tag)
			}
		}
	}
	for _, tag := range tags {
		document.Tags = append(document.Tags, openapi.Tag{Name: tag})
	}
	if len(builder.components) > 0 {
		document.Components = &openapi.Components{Schemas: builder.components}
	}
	return document
}

// describe is the operation as the document lists it.
func (declared *operation) describe(builder *schemaBuilder, formats []BodyFormat) *openapi.Operation {
	described := &openapi.Operation{
		OperationID: declared.operationID(),
		Summary:     declared.summary,
		Description: declared.description,
		Tags:        declared.tags,
		Deprecated:  declared.deprecated,
		Responses:   map[string]*openapi.Response{},
	}
	nothing := reflect.TypeFor[Nothing]()
	problems := slices.Clone(declared.problems)
	inQuery := false
	for _, field := range declared.fields {
		place := openapi.InQuery
		if field.inPath {
			place = openapi.InPath
			problems = append(problems, StatusNotFound)
		} else {
			inQuery = true
		}
		described.Parameters = append(described.Parameters, openapi.Parameter{
			Name:     field.name,
			In:       place,
			Required: field.inPath,
			Schema:   builder.schemaOf(declared.address.FieldByIndex(field.index).Type),
		})
	}
	if inQuery {
		problems = append(problems, StatusBadRequest)
	}
	if declared.body != nothing {
		content := map[string]*openapi.MediaType{}
		for _, format := range formats {
			content[string(format.MediaType)] = &openapi.MediaType{Schema: builder.schemaOf(declared.body)}
		}
		if form := builder.formSchemaOf(declared.body); form != nil {
			content[string(MediaTypeForm)] = &openapi.MediaType{Schema: form}
		}
		described.RequestBody = &openapi.RequestBody{Required: true, Content: content}
		problems = append(problems, StatusBadRequest, StatusContentTooLarge, StatusUnsupportedMediaType)
		if reflect.PointerTo(declared.body).Implements(reflect.TypeFor[validated]()) {
			problems = append(problems, StatusUnprocessableContent)
		}
	}
	success := declared.answers
	if success == 0 {
		success = StatusOK
		if declared.answer == nothing {
			success = StatusNoContent
		}
	}
	answer := &openapi.Response{Description: success.Text()}
	if declared.answer != nothing && success.carriesBody() {
		answer.Content = map[string]*openapi.MediaType{}
		for _, format := range formats {
			answer.Content[string(format.MediaType)] = &openapi.MediaType{Schema: builder.schemaOf(declared.answer)}
		}
		problems = append(problems, StatusNotAcceptable)
	}
	described.Responses[strconv.Itoa(int(success))] = answer
	problem := builder.schemaOf(reflect.TypeFor[Problem]())
	for _, status := range problems {
		key := strconv.Itoa(int(status))
		if _, listed := described.Responses[key]; !listed {
			described.Responses[key] = problemResponse(status.Text(), problem)
		}
	}
	described.Responses["default"] = problemResponse("Any other problem", problem)
	return described
}

// problemResponse is a response that reports a problem, described as
// description.
func problemResponse(description string, problem *openapi.Schema) *openapi.Response {
	return &openapi.Response{
		Description: description,
		Content:     map[string]*openapi.MediaType{string(MediaTypeProblemJSON): {Schema: problem}},
	}
}

// operationID is the operation's identifier: the one OperationID names, its
// handler's name, or its method and path in camel case, such as
// getApiBooksId.
func (declared *operation) operationID() string {
	if declared.identifier != "" {
		return declared.identifier
	}
	if declared.handlerName != "" {
		return declared.handlerName
	}
	identifier := strings.ToLower(string(declared.method))
	for _, word := range strings.FieldsFunc(openAPIPath(declared.path), func(character rune) bool {
		return !unicode.IsLetter(character) && !unicode.IsDigit(character)
	}) {
		identifier += strings.ToUpper(word[:1]) + word[1:]
	}
	return identifier
}

// openAPIPath writes a route path as OpenAPI writes paths: each variable as
// {name}, without a pattern of its own.
func openAPIPath(path LocationPath) string {
	pattern := string(path)
	variables, err := pathVariables(pattern)
	if err != nil {
		return pattern
	}
	var written strings.Builder
	last := 0
	for _, variable := range variables {
		written.WriteString(pattern[last:variable.start])
		written.WriteString("{" + variable.name + "}")
		last = variable.end
	}
	written.WriteString(pattern[last:])
	return written.String()
}
