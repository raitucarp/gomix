package gomix

import (
	"reflect"
	"strings"
	"time"
	"unicode"

	"github.com/raitucarp/gomix/openapi"
)

// schemaBuilder writes Go types as JSON Schema, the way encoding/json
// writes their values. A named struct becomes a schema of the document's
// components, referred to by name.
type schemaBuilder struct {
	components map[string]*openapi.Schema
	names      map[reflect.Type]string
}

func newSchemaBuilder() *schemaBuilder {
	return &schemaBuilder{components: map[string]*openapi.Schema{}, names: map[reflect.Type]string{}}
}

var (
	timeType  = reflect.TypeFor[time.Time]()
	bytesType = reflect.TypeFor[[]byte]()
)

// schemaOf is the schema of values of kind.
func (builder *schemaBuilder) schemaOf(kind reflect.Type) *openapi.Schema {
	switch {
	case kind == timeType:
		return &openapi.Schema{Types: []openapi.SchemaType{openapi.TypeString}, Format: "date-time"}
	case kind == bytesType:
		return &openapi.Schema{Types: []openapi.SchemaType{openapi.TypeString}, ContentEncoding: "base64"}
	case kind.Kind() != reflect.Pointer && isText(kind):
		return &openapi.Schema{Types: []openapi.SchemaType{openapi.TypeString}}
	}
	switch kind.Kind() {
	case reflect.Pointer:
		return nullable(builder.schemaOf(kind.Elem()))
	case reflect.Bool:
		return &openapi.Schema{Types: []openapi.SchemaType{openapi.TypeBoolean}}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint64, reflect.Uintptr:
		return &openapi.Schema{Types: []openapi.SchemaType{openapi.TypeInteger}}
	case reflect.Int32, reflect.Uint32:
		return &openapi.Schema{Types: []openapi.SchemaType{openapi.TypeInteger}, Format: "int32"}
	case reflect.Int64:
		return &openapi.Schema{Types: []openapi.SchemaType{openapi.TypeInteger}, Format: "int64"}
	case reflect.Float32:
		return &openapi.Schema{Types: []openapi.SchemaType{openapi.TypeNumber}, Format: "float"}
	case reflect.Float64:
		return &openapi.Schema{Types: []openapi.SchemaType{openapi.TypeNumber}, Format: "double"}
	case reflect.String:
		return &openapi.Schema{Types: []openapi.SchemaType{openapi.TypeString}}
	case reflect.Slice, reflect.Array:
		return &openapi.Schema{Types: []openapi.SchemaType{openapi.TypeArray}, Items: builder.schemaOf(kind.Elem())}
	case reflect.Map:
		return &openapi.Schema{Types: []openapi.SchemaType{openapi.TypeObject}, AdditionalProperties: builder.schemaOf(kind.Elem())}
	case reflect.Struct:
		if kind.Name() == "" {
			return builder.objectOf(kind)
		}
		return openapi.ReferenceTo(builder.componentOf(kind))
	}
	return &openapi.Schema{}
}

// componentOf names the struct kind among the components, writing its
// schema there the first time.
func (builder *schemaBuilder) componentOf(kind reflect.Type) string {
	if name, known := builder.names[kind]; known {
		return name
	}
	name := componentName(kind.Name())
	if _, taken := builder.components[name]; taken {
		packageName := kind.PkgPath()[strings.LastIndex(kind.PkgPath(), "/")+1:]
		name = componentName(packageName + "." + kind.Name())
	}
	builder.names[kind] = name
	builder.components[name] = &openapi.Schema{}
	*builder.components[name] = *builder.objectOf(kind)
	return name
}

// componentName writes a type's name with only the characters a component's
// name may hold: Page[main.Book] becomes Page_main.Book_.
func componentName(name string) string {
	return strings.Map(func(character rune) rune {
		if unicode.IsLetter(character) || unicode.IsDigit(character) || character == '.' || character == '-' || character == '_' {
			return character
		}
		return '_'
	}, name)
}

// objectOf is the schema of a struct: each field under its JSON name,
// required unless omitempty or omitzero may leave it out. Embedded structs
// without a name of their own lend their fields, as encoding/json does.
func (builder *schemaBuilder) objectOf(kind reflect.Type) *openapi.Schema {
	schema := &openapi.Schema{Types: []openapi.SchemaType{openapi.TypeObject}, Properties: map[string]*openapi.Schema{}}
	for _, field := range reflect.VisibleFields(kind) {
		name, options, tagged := jsonName(field)
		if name == "-" && options == "" {
			continue
		}
		if field.Anonymous && !tagged && indirect(field.Type).Kind() == reflect.Struct {
			continue
		}
		if !field.IsExported() || (len(field.Index) > 1 && !promoted(kind, field)) {
			continue
		}
		if name == "" {
			name = field.Name
		}
		if _, seen := schema.Properties[name]; seen {
			continue
		}
		property := builder.schemaOf(field.Type)
		if hasOption(options, "string") {
			property = &openapi.Schema{Types: []openapi.SchemaType{openapi.TypeString}}
		}
		schema.Properties[name] = property
		schema.PropertyOrder = append(schema.PropertyOrder, name)
		if !hasOption(options, "omitempty") && !hasOption(options, "omitzero") {
			schema.Required = append(schema.Required, name)
		}
	}
	return schema
}

// promoted tells whether a field of an embedded struct reaches the outer
// struct's JSON: every struct on its way is embedded without a JSON name.
func promoted(kind reflect.Type, field reflect.StructField) bool {
	for depth := 1; depth < len(field.Index); depth++ {
		outer := kind.FieldByIndex(field.Index[:depth])
		if _, _, tagged := jsonName(outer); tagged || !outer.Anonymous {
			return false
		}
	}
	return true
}

// jsonName reads a field's json tag: its name, its options, and whether
// the tag names it.
func jsonName(field reflect.StructField) (string, string, bool) {
	tag, found := field.Tag.Lookup("json")
	if !found {
		return "", "", false
	}
	name, options, _ := strings.Cut(tag, ",")
	return name, options, name != ""
}

// hasOption tells whether a json tag's options hold option.
func hasOption(options string, option string) bool {
	for _, given := range strings.Split(options, ",") {
		if given == option {
			return true
		}
	}
	return false
}

// indirect is the type a pointer type points at, or kind itself.
func indirect(kind reflect.Type) reflect.Type {
	if kind.Kind() == reflect.Pointer {
		return kind.Elem()
	}
	return kind
}

// nullable lets schema be null too.
func nullable(schema *openapi.Schema) *openapi.Schema {
	if schema.Reference != "" || len(schema.Types) == 0 {
		return &openapi.Schema{AnyOf: []*openapi.Schema{schema, {Types: []openapi.SchemaType{openapi.TypeNull}}}}
	}
	copied := *schema
	copied.Types = append(append([]openapi.SchemaType{}, schema.Types...), openapi.TypeNull)
	return &copied
}

// formSchemaOf is the schema of a form body of kind: its fields with form
// tags, under their form names. A kind with none has no form schema.
func (builder *schemaBuilder) formSchemaOf(kind reflect.Type) *openapi.Schema {
	if kind.Kind() != reflect.Struct {
		return nil
	}
	schema := &openapi.Schema{Types: []openapi.SchemaType{openapi.TypeObject}, Properties: map[string]*openapi.Schema{}}
	for _, field := range reflect.VisibleFields(kind) {
		name, tagged := field.Tag.Lookup("form")
		if !field.IsExported() || !tagged || name == "" || name == "-" || !holdsValue(field.Type, true) {
			continue
		}
		schema.Properties[name] = builder.schemaOf(field.Type)
		schema.PropertyOrder = append(schema.PropertyOrder, name)
	}
	if len(schema.Properties) == 0 {
		return nil
	}
	return schema
}
