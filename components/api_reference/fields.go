package api_reference

import (
	"slices"
	"strconv"
	"strings"

	"github.com/raitucarp/gomix/components/badge"
	"github.com/raitucarp/gomix/components/internal/messages"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/i18n"
	"github.com/raitucarp/gomix/openapi"
)

// subheading names a part of an operation or a schema.
func subheading(title i18n.Phrase) *element.HtmlElement {
	return recipe.Part(element.H4(element.Translation(title)).Element(), partSubheading)
}

// fields lists rows of a name and what is said of it.
func fields(rows ...*element.HtmlElement) *element.HtmlElement {
	list := recipe.Part(element.Dl().Element(), partFields)
	for _, row := range rows {
		list.Children(row)
	}
	return list
}

// field is a row of fields: name, and values about it.
func field(name *element.HtmlElement, values ...element.IsElement) *element.HtmlElement {
	return recipe.Part(element.Div(
		recipe.Part(element.Dt(name).Element(), partFieldName),
		recipe.Part(element.Dd(values...).Element(), partFieldValue),
	).Element(), partField)
}

// note is a quiet remark on a field, such as where a parameter goes.
func note(words *element.HtmlElement) *element.HtmlElement {
	return recipe.Part(element.Span(words).Element(), partNote)
}

// parameters are an operation's parameters: each name, type, place and
// whether it is required.
func parameters(list []openapi.Parameter) *element.HtmlElement {
	var rows []*element.HtmlElement
	for _, parameter := range list {
		values := []element.IsElement{typeOf(parameter.Schema), note(element.Text(string(parameter.In)))}
		if parameter.Required {
			values = append(values, requiredNote())
		}
		rows = append(rows, field(element.Text(parameter.Name), values...))
	}
	return fields(rows...)
}

// requiredNote says a field is required.
func requiredNote() *element.HtmlElement {
	return badge.Root(element.Translation(messages.Messages.ApiReferenceRequired())).Palette(ui.PaletteOrange).Element()
}

// contentFields are a body in each of its media types.
func contentFields(content map[string]*openapi.MediaType) *element.HtmlElement {
	var rows []*element.HtmlElement
	for _, mediaType := range sortedKeys(content) {
		rows = append(rows, field(element.Text(mediaType), typeOf(content[mediaType].Schema)))
	}
	return fields(rows...)
}

// responses are an operation's answers, by status: each status, what it
// means, and the type of its body.
func responses(answers map[string]*openapi.Response) *element.HtmlElement {
	statuses := sortedKeys(answers)
	// default comes last, after every status.
	slices.SortStableFunc(statuses, func(first, second string) int {
		return boolOrder(first == "default") - boolOrder(second == "default")
	})
	var rows []*element.HtmlElement
	for _, status := range statuses {
		answer := answers[status]
		values := []element.IsElement{element.Span(element.Text(answer.Description))}
		if mediaTypes := sortedKeys(answer.Content); len(mediaTypes) > 0 {
			values = append(values, typeOf(answer.Content[mediaTypes[0]].Schema), note(element.Text(strings.Join(mediaTypes, ", "))))
		}
		rows = append(rows, field(statusBadge(status).Element(), values...))
	}
	return fields(rows...)
}

// schemas are the document's named schemas, each with its properties.
func schemas(named map[string]*openapi.Schema) *element.HtmlElement {
	section := recipe.Part(element.Section(
		recipe.Part(element.H2(element.Translation(messages.Messages.ApiReferenceSchemas())).Element(), partGroupTitle),
	).Element(), partGroup)
	for _, name := range sortedKeys(named) {
		schema := named[name]
		card := recipe.Part(element.Article(
			recipe.Part(element.H3(element.Code(element.Text(name))).Element(), partSummary),
		).Element(), partOperation)
		card.Id(element.ElementIdentifier(schemaAnchor(name)))
		order := schema.PropertyOrder
		if len(order) == 0 {
			order = sortedKeys(schema.Properties)
		}
		var rows []*element.HtmlElement
		for _, property := range order {
			values := []element.IsElement{typeOf(schema.Properties[property])}
			if slices.Contains(schema.Required, property) {
				values = append(values, requiredNote())
			}
			rows = append(rows, field(element.Text(property), values...))
		}
		if len(rows) > 0 {
			card.Children(fields(rows...))
		}
		section.Children(card)
	}
	return section
}

// schemaAnchor is the address of a named schema within the page.
func schemaAnchor(name string) string {
	return "schema-" + name
}

// typeOf says what a schema allows, such as string (date-time), list of
// Book or Author | null, linking each named schema to its card.
func typeOf(schema *openapi.Schema) *element.HtmlElement {
	part := recipe.Part(element.Span().Element(), partType)
	describeInto(part, schema)
	return part
}

// describeInto writes what schema allows into part.
func describeInto(part *element.HtmlElement, schema *openapi.Schema) {
	switch {
	case schema == nil:
		part.Children(element.Text("any"))
	case schema.Reference != "":
		part.Children(element.A(element.Text(schema.ReferenceName())).Href("#" + schemaAnchor(schema.ReferenceName())))
	case len(schema.AnyOf) > 0:
		for index, choice := range schema.AnyOf {
			if index > 0 {
				part.Children(element.Text(" | "))
			}
			describeInto(part, choice)
		}
	case len(schema.Types) == 0:
		part.Children(element.Text("any"))
	default:
		for index, kind := range schema.Types {
			if index > 0 {
				part.Children(element.Text(" | "))
			}
			list := element.Translation(messages.Messages.ApiReferenceListOf(plainType(schema.Items)))
			switch {
			case kind == openapi.TypeArray && referenceIn(schema.Items) != "":
				part.Children(element.A(list).Href("#" + schemaAnchor(referenceIn(schema.Items))))
			case kind == openapi.TypeArray:
				part.Children(list)
			case schema.Format != "" && kind != openapi.TypeNull:
				part.Children(element.Text(string(kind) + " (" + schema.Format + ")"))
			default:
				part.Children(element.Text(string(kind)))
			}
		}
	}
}

// referenceIn is the name of the schema that schema refers to, directly
// or as one of its choices, or "".
func referenceIn(schema *openapi.Schema) string {
	if schema == nil {
		return ""
	}
	if schema.Reference != "" {
		return schema.ReferenceName()
	}
	for _, choice := range schema.AnyOf {
		if name := referenceIn(choice); name != "" {
			return name
		}
	}
	return ""
}

// plainType says what a schema allows as plain text, for the item of a
// list.
func plainType(schema *openapi.Schema) string {
	switch {
	case schema == nil:
		return "any"
	case schema.Reference != "":
		return schema.ReferenceName()
	case len(schema.AnyOf) > 0:
		choices := make([]string, 0, len(schema.AnyOf))
		for _, choice := range schema.AnyOf {
			choices = append(choices, plainType(choice))
		}
		return strings.Join(choices, " | ")
	case len(schema.Types) == 0:
		return "any"
	}
	kinds := make([]string, 0, len(schema.Types))
	for _, kind := range schema.Types {
		kinds = append(kinds, string(kind))
	}
	return strings.Join(kinds, " | ")
}

// methodBadge shows a method, coloured by what it does: reading in blue,
// adding in green, changing in orange or cyan, removing in red.
func methodBadge(method string) *badge.RootComponent {
	palette := ui.PaletteGray
	switch method {
	case "GET":
		palette = ui.PaletteBlue
	case "POST":
		palette = ui.PaletteGreen
	case "PUT":
		palette = ui.PaletteOrange
	case "PATCH":
		palette = ui.PaletteCyan
	case "DELETE":
		palette = ui.PaletteRed
	}
	return badge.Root(element.Text(method)).Palette(palette)
}

// statusBadge shows a status, coloured by its class: success in green,
// redirection in blue, the client's problems in orange, the server's in
// red, and default in gray.
func statusBadge(status string) *badge.RootComponent {
	palette := ui.PaletteGray
	if code, err := strconv.Atoi(status); err == nil {
		switch code / 100 {
		case 2:
			palette = ui.PaletteGreen
		case 3:
			palette = ui.PaletteBlue
		case 4:
			palette = ui.PaletteOrange
		case 5:
			palette = ui.PaletteRed
		}
	}
	return badge.Root(element.Text(status)).Palette(palette)
}

// sortedKeys are the keys of a map in order.
func sortedKeys[Value any](items map[string]Value) []string {
	keys := make([]string, 0, len(items))
	for key := range items {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys
}

// boolOrder is 1 for true and 0 for false, to sort by a condition.
func boolOrder(condition bool) int {
	if condition {
		return 1
	}
	return 0
}
