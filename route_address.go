package gomix

import (
	"errors"
	"fmt"
	"net/url"
	"reflect"
	"slices"
	"strings"
)

// addressField is a field of a route's address struct: where it is in
// the struct and its name in the path or the query string.
type addressField struct {
	index  []int
	name   string
	inPath bool
}

// addressFields are the fields of a route's address struct.
type addressFields []addressField

// fieldsOf reads the fields of the address struct Address. Each exported
// field says where it goes with a route or a query tag; a field with
// neither, or of a type an address cannot hold, is an error, as are two
// fields with one name.
func fieldsOf[Address any]() (addressFields, error) {
	kind := reflect.TypeFor[Address]()
	if kind.Kind() != reflect.Struct {
		return nil, fmt.Errorf("the address %s is not a struct", kind)
	}
	var fields addressFields
	seen := map[string]bool{}
	for _, field := range reflect.VisibleFields(kind) {
		if !field.IsExported() || field.Anonymous {
			continue
		}
		pathName, inPath := field.Tag.Lookup("route")
		queryName, inQuery := field.Tag.Lookup("query")
		switch {
		case inPath && inQuery:
			return nil, fmt.Errorf("the field %s is tagged both route and query", field.Name)
		case !inPath && !inQuery:
			return nil, fmt.Errorf("the field %s needs a route or a query tag", field.Name)
		}
		name := pathName
		if inQuery {
			name = queryName
		}
		if name == "" {
			return nil, fmt.Errorf("the field %s has an empty tag", field.Name)
		}
		key := fmt.Sprint(inPath, name)
		if seen[key] {
			return nil, fmt.Errorf("two fields are named %s", name)
		}
		seen[key] = true
		if !holdsValue(field.Type, inQuery) {
			return nil, fmt.Errorf("the field %s is a %s, which an address cannot hold", field.Name, field.Type)
		}
		fields = append(fields, addressField{index: field.Index, name: name, inPath: inPath})
	}
	return fields, nil
}

// match checks that the path fields are the variables of the pattern,
// no more and no fewer.
func (fields addressFields) match(variables []pathVariable) error {
	var missing, extra []string
	for _, variable := range variables {
		if !slices.ContainsFunc(fields, func(field addressField) bool { return field.inPath && field.name == variable.name }) {
			missing = append(missing, variable.name)
		}
	}
	for _, field := range fields {
		if field.inPath && !slices.ContainsFunc(variables, func(variable pathVariable) bool { return variable.name == field.name }) {
			extra = append(extra, field.name)
		}
	}
	var problems []string
	if len(missing) > 0 {
		problems = append(problems, "no field tagged route for "+strings.Join(missing, ", "))
	}
	if len(extra) > 0 {
		problems = append(problems, "no variable in the path for "+strings.Join(extra, ", "))
	}
	if len(problems) > 0 {
		return errors.New(strings.Join(problems, "; "))
	}
	return nil
}

// path writes the path fields of address, by variable name.
func (fields addressFields) path(address any) map[string]string {
	value := reflect.ValueOf(address)
	values := map[string]string{}
	for _, field := range fields {
		if field.inPath {
			values[field.name] = formatValue(value.FieldByIndex(field.index))
		}
	}
	return values
}

// query writes the query fields of address that hold more than their
// zero value; a slice writes the parameter once for each of its items.
func (fields addressFields) query(address any) url.Values {
	value := reflect.ValueOf(address)
	query := url.Values{}
	for _, field := range fields {
		item := value.FieldByIndex(field.index)
		if field.inPath || item.IsZero() {
			continue
		}
		if item.Kind() == reflect.Slice && !isText(item.Type()) {
			for index := range item.Len() {
				query.Add(field.name, formatValue(item.Index(index)))
			}
			continue
		}
		query.Set(field.name, formatValue(item))
	}
	return query
}

// read fills address, a pointer to the address struct, from the path's
// variables and the query string.
func (fields addressFields) read(address any, pathValue func(string) string, query url.Values) error {
	value := reflect.ValueOf(address).Elem()
	for _, field := range fields {
		item := value.FieldByIndex(field.index)
		if field.inPath {
			text := pathValue(field.name)
			if err := parseValue(text, item); err != nil {
				return &addressValueError{name: field.name, text: text, inPath: true, err: err}
			}
			continue
		}
		texts, given := query[field.name]
		if !given {
			continue
		}
		if item.Kind() == reflect.Slice && !isText(item.Type()) {
			items := reflect.MakeSlice(item.Type(), len(texts), len(texts))
			for index, text := range texts {
				if err := parseValue(text, items.Index(index)); err != nil {
					return &addressValueError{name: field.name, text: text, err: err}
				}
			}
			item.Set(items)
			continue
		}
		if err := parseValue(texts[0], item); err != nil {
			return &addressValueError{name: field.name, text: texts[0], err: err}
		}
	}
	return nil
}

// addressValueError is a variable of an address whose text does not fit
// its field, such as page=two for an int: in the path, the address names
// nothing; in the query string, it asks for something wrong.
type addressValueError struct {
	name   string
	text   string
	inPath bool
	err    error
}

func (failure *addressValueError) Error() string {
	return fmt.Sprintf("%s %q: %v", failure.name, failure.text, failure.err)
}

func (failure *addressValueError) Unwrap() error {
	return failure.err
}
