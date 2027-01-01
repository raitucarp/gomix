package api_reference

import (
	"slices"
	"strings"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/badge"
	"github.com/raitucarp/gomix/components/internal/messages"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/openapi"
)

// RootComponent is an API reference.
type RootComponent struct {
	element *element.HtmlElement
}

// Root draws document: its title, version and description, a list of its
// operations, the operations grouped by tag, and its schemas.
func Root(document *openapi.Document) *RootComponent {
	reference := &RootComponent{element: element.Div().Element()}
	recipe.Part(reference.element, ui.RootPart)
	operations := listed(document)
	reference.element.Children(header(document), contents(operations))
	for _, group := range grouped(document, operations) {
		reference.element.Children(group)
	}
	if document.Components != nil && len(document.Components.Schemas) > 0 {
		reference.element.Children(schemas(document.Components.Schemas))
	}
	return reference
}

// Element returns the reference's element.
func (reference *RootComponent) Element() *element.HtmlElement { return reference.element }

// Component returns the reference for utility styles.
func (reference *RootComponent) Component() *components.Comp {
	return &components.Comp{El: reference.element}
}

// listedOperation is an operation with its path and method.
type listedOperation struct {
	path string
	openapi.MethodOperation
}

// anchor is the address of the operation within the page.
func (operation listedOperation) anchor() string {
	if operation.Operation.OperationID != "" {
		return "operation-" + operation.Operation.OperationID
	}
	return "operation-" + strings.ToLower(operation.Method) + strings.NewReplacer("/", "-", "{", "", "}", "").Replace(operation.path)
}

// listed are the document's operations, by path, then in the order OpenAPI
// lists methods.
func listed(document *openapi.Document) []listedOperation {
	paths := make([]string, 0, len(document.Paths))
	for path := range document.Paths {
		paths = append(paths, path)
	}
	slices.Sort(paths)
	var operations []listedOperation
	for _, path := range paths {
		for _, operation := range document.Paths[path].Operations() {
			operations = append(operations, listedOperation{path: path, MethodOperation: operation})
		}
	}
	return operations
}

// header is the document's title, version and description.
func header(document *openapi.Document) *element.HtmlElement {
	title := recipe.Part(element.H1(element.Text(document.Info.Title)).Element(), partTitle)
	if document.Info.Version != "" {
		title.Children(badge.Root(element.Translation(messages.Messages.ApiReferenceVersion(document.Info.Version))).Palette(ui.PaletteGray))
	}
	part := recipe.Part(element.Header(title).Element(), partHeader)
	if document.Info.Description != "" {
		part.Children(recipe.Part(element.P(element.Text(document.Info.Description)).Element(), partDescription))
	}
	return part
}

// contents lists the operations, each linking to its card.
func contents(operations []listedOperation) *element.HtmlElement {
	list := recipe.Part(element.Ul().Element(), partContents)
	for _, operation := range operations {
		label := operation.Operation.Summary
		if label == "" {
			label = operation.path
		}
		list.Children(element.Li(element.A(
			methodBadge(operation.Method),
			element.Text(" "+label),
		).Href("#" + operation.anchor())))
	}
	navigation := element.Nav(list).Element()
	navigation.AriaTranslation("label", messages.Messages.ApiReferenceOperations())
	return navigation
}

// grouped are the operations as sections, one for each of the document's
// tags in its order, then one of those without a tag.
func grouped(document *openapi.Document, operations []listedOperation) []*element.HtmlElement {
	var names []string
	for _, tag := range document.Tags {
		names = append(names, tag.Name)
	}
	var untagged []listedOperation
	byTag := map[string][]listedOperation{}
	for _, operation := range operations {
		if len(operation.Operation.Tags) == 0 {
			untagged = append(untagged, operation)
			continue
		}
		tag := operation.Operation.Tags[0]
		if !slices.Contains(names, tag) {
			names = append(names, tag)
		}
		byTag[tag] = append(byTag[tag], operation)
	}
	var groups []*element.HtmlElement
	for _, name := range names {
		if len(byTag[name]) > 0 {
			groups = append(groups, group(element.Text(name), byTag[name]))
		}
	}
	if len(untagged) > 0 {
		groups = append(groups, group(element.Translation(messages.Messages.ApiReferenceOperations()), untagged))
	}
	return groups
}

// group is a section of operations under title.
func group(title *element.HtmlElement, operations []listedOperation) *element.HtmlElement {
	section := recipe.Part(element.Section(recipe.Part(element.H2(title).Element(), partGroupTitle)).Element(), partGroup)
	for _, operation := range operations {
		section.Children(operationCard(operation))
	}
	return section
}

// operationCard is an operation: its method and path, what it is for, its
// parameters, body and responses.
func operationCard(operation listedOperation) *element.HtmlElement {
	described := operation.Operation
	signature := recipe.Part(element.Div(
		methodBadge(operation.Method),
		recipe.Part(element.Code(element.Text(operation.path)).Element(), partPath),
	).Element(), partSignature)
	if described.Deprecated {
		signature.Children(badge.Root(element.Translation(messages.Messages.ApiReferenceDeprecated())).Palette(ui.PaletteGray))
	}
	summary := described.Summary
	if summary == "" {
		summary = operation.Method + " " + operation.path
	}
	card := recipe.Part(element.Article(
		signature,
		recipe.Part(element.H3(element.Text(summary)).Element(), partSummary),
	).Element(), partOperation)
	card.Id(element.ElementIdentifier(operation.anchor()))
	if described.Description != "" {
		card.Children(recipe.Part(element.P(element.Text(described.Description)).Element(), partDescription))
	}
	if len(described.Parameters) > 0 {
		card.Children(subheading(messages.Messages.ApiReferenceParameters()), parameters(described.Parameters))
	}
	if described.RequestBody != nil {
		card.Children(subheading(messages.Messages.ApiReferenceRequestBody()), contentFields(described.RequestBody.Content))
	}
	card.Children(subheading(messages.Messages.ApiReferenceResponses()), responses(described.Responses))
	return card
}
