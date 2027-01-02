package validation

import (
	"fmt"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// fieldPlan is how to check one field of a struct type: where it is,
// what it is called, and its rules, or, for a nested struct, that its own
// fields are checked.
type fieldPlan struct {
	index  []int
	name   string
	rules  []fieldRule
	nested bool
}

// fieldRule is one rule of a field, read from its tag.
type fieldRule struct {
	kind    Rule
	text    string
	number  float64
	count   int
	options []string
	pattern *regexp.Regexp
	other   []int
}

// plans keeps each struct type's plan, read from its tags once.
var plans sync.Map

// planOf is the plan for checking structure's fields.
func planOf(structure reflect.Type) []fieldPlan {
	if plan, found := plans.Load(structure); found {
		return plan.([]fieldPlan)
	}
	var plan []fieldPlan
	for _, field := range reflect.VisibleFields(structure) {
		if !field.IsExported() || field.Anonymous {
			continue
		}
		tag, tagged := field.Tag.Lookup(TagName)
		if tag == "-" {
			continue
		}
		name := sentName(field)
		if !tagged {
			if isNested(field.Type) {
				plan = append(plan, fieldPlan{index: field.Index, name: name, nested: true})
			}
			continue
		}
		plan = append(plan, fieldPlan{index: field.Index, name: name, rules: readRules(structure, field, tag)})
	}
	actual, _ := plans.LoadOrStore(structure, plan)
	return actual.([]fieldPlan)
}

// sentName is the name field is sent by: its form tag, else its json tag,
// else its Go name.
func sentName(field reflect.StructField) string {
	for _, key := range []string{"form", "json"} {
		if tag, tagged := field.Tag.Lookup(key); tagged {
			if name, _, _ := strings.Cut(tag, ","); name != "" && name != "-" {
				return name
			}
		}
	}
	return field.Name
}

// isNested is whether a field of kind is a struct whose fields are
// checked in turn: any struct but time.Time.
func isNested(kind reflect.Type) bool {
	for kind.Kind() == reflect.Pointer {
		kind = kind.Elem()
	}
	return kind.Kind() == reflect.Struct && kind != reflect.TypeFor[time.Time]()
}

// readRules reads the rules of tag on field of structure.
func readRules(structure reflect.Type, field reflect.StructField, tag string) []fieldRule {
	var rules []fieldRule
	for tag != "" {
		var piece string
		if strings.HasPrefix(tag, string(RulePattern)+"=") {
			piece, tag = tag, ""
		} else {
			piece, tag, _ = strings.Cut(tag, ",")
		}
		piece = strings.TrimSpace(piece)
		if piece == "" {
			continue
		}
		rules = append(rules, readRule(structure, field, piece))
	}
	return rules
}

// readRule reads one rule, word=value or a word alone, of field.
func readRule(structure reflect.Type, field reflect.StructField, piece string) fieldRule {
	word, value, _ := strings.Cut(piece, "=")
	rule := fieldRule{kind: Rule(word), text: value}
	mistake := func(problem string) {
		panic(fmt.Sprintf("validation: %s.%s: %q: %s", structure.Name(), field.Name, piece, problem))
	}
	kind := field.Type
	for kind.Kind() == reflect.Pointer {
		kind = kind.Elem()
	}
	switch rule.kind {
	case RuleRequired:
	case RuleMinimum, RuleMaximum:
		if !isNumber(kind) {
			mistake("only a number has a minimum or maximum; use minimum-length or maximum-length for text")
		}
		parsed, err := strconv.ParseFloat(value, 64)
		if err != nil {
			mistake("the value is not a number")
		}
		rule.number = parsed
	case RuleMinimumLength, RuleMaximumLength:
		switch kind.Kind() {
		case reflect.String, reflect.Slice, reflect.Array, reflect.Map:
		default:
			mistake("only text or a list has a length")
		}
		parsed, err := strconv.Atoi(value)
		if err != nil || parsed < 0 {
			mistake("the length is not a whole number")
		}
		rule.count = parsed
	case RuleEmail, RuleWebAddress, RulePattern:
		if kind.Kind() != reflect.String {
			mistake("only text can be checked so")
		}
		if rule.kind == RulePattern {
			pattern, err := regexp.Compile(`^(?:` + value + `)$`)
			if err != nil {
				mistake(err.Error())
			}
			rule.pattern = pattern
		}
	case RuleOneOf:
		rule.options = strings.Fields(value)
		if len(rule.options) == 0 {
			mistake("name the values, separated by spaces")
		}
	case RuleSameAs:
		other, found := structure.FieldByName(value)
		if !found || other.Type != field.Type {
			mistake("no field of that name and type to compare with")
		}
		rule.other = other.Index
	default:
		mistake("no such rule")
	}
	return rule
}

// isNumber is whether kind is a number of any size.
func isNumber(kind reflect.Type) bool {
	switch kind.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		return true
	}
	return false
}
