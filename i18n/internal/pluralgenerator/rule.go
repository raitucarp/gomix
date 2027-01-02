package main

import (
	"fmt"
	"regexp"
	"strings"
)

// operandFields are the fields of i18n's pluralOperands that hold each
// operand of the CLDR's plural rules, and for n, the number itself, the
// method that reads it. The CLDR names the exponent both c and e.
var operandFields = map[string]string{
	"n": "operands.wholeNumber()",
	"i": "operands.integer",
	"v": "operands.fractionDigits",
	"w": "operands.significantFractionDigits",
	"f": "operands.fraction",
	"t": "operands.significantFraction",
	"e": "operands.exponent",
	"c": "operands.exponent",
}

// ruleToken matches a token of a plural rule: a word, a range, a number
// or an operator.
var ruleToken = regexp.MustCompile(`[a-z]+|\d+\.\.\d+|\d+|!=|=|%|,|\S`)

// ruleParser reads a plural rule's condition, such as
// v = 0 and i % 10 = 2..4 or f != 0, as a Go expression over the
// operands.
type ruleParser struct {
	rule   string
	tokens []string
	next   int
}

// goCondition writes the condition of a plural rule as a Go expression.
func goCondition(condition string) (string, error) {
	parser := &ruleParser{rule: condition, tokens: ruleToken.FindAllString(condition, -1)}
	expression, err := parser.or()
	if err != nil {
		return "", err
	}
	if parser.next != len(parser.tokens) {
		return "", parser.failure("an end")
	}
	return expression, nil
}

// or reads relations joined by and, then by or.
func (parser *ruleParser) or() (string, error) {
	var alternatives []string
	for {
		var relations []string
		for {
			relation, err := parser.relation()
			if err != nil {
				return "", err
			}
			relations = append(relations, relation)
			if !parser.accept("and") {
				break
			}
		}
		alternatives = append(alternatives, strings.Join(relations, " && "))
		if !parser.accept("or") {
			return strings.Join(alternatives, " || "), nil
		}
	}
}

// relation reads an operand, its modulus if any, = or != and a list of
// values and ranges.
func (parser *ruleParser) relation() (string, error) {
	operand := parser.take()
	field, known := operandFields[operand]
	if !known {
		return "", parser.failure("an operand")
	}
	if parser.accept("%") {
		modulus := parser.take()
		if !isNumber(modulus) {
			return "", parser.failure("a modulus")
		}
		field += "%" + modulus
	}
	negated := false
	switch parser.take() {
	case "=":
	case "!=":
		negated = true
	default:
		return "", parser.failure("= or !=")
	}
	var matches []string
	for {
		item := parser.take()
		low, high, isRange := strings.Cut(item, "..")
		switch {
		case isRange && isNumber(low) && isNumber(high):
			matches = append(matches, field+" >= "+low+" && "+field+" <= "+high)
		case isNumber(item):
			matches = append(matches, field+" == "+item)
		default:
			return "", parser.failure("a value or a range")
		}
		if !parser.accept(",") {
			break
		}
	}
	match := strings.Join(matches, " || ")
	if negated {
		return "!(" + match + ")", nil
	}
	return "(" + match + ")", nil
}

// take is the next token, or nothing at the end.
func (parser *ruleParser) take() string {
	if parser.next == len(parser.tokens) {
		return ""
	}
	parser.next++
	return parser.tokens[parser.next-1]
}

// accept takes the next token if it is token.
func (parser *ruleParser) accept(token string) bool {
	if parser.next < len(parser.tokens) && parser.tokens[parser.next] == token {
		parser.next++
		return true
	}
	return false
}

// failure says what the parser wanted and where.
func (parser *ruleParser) failure(wanted string) error {
	return fmt.Errorf("plural rule %q: wanted %s at token %d", parser.rule, wanted, parser.next)
}

// isNumber reports whether token is a whole number.
func isNumber(token string) bool {
	if token == "" {
		return false
	}
	for _, character := range token {
		if character < '0' || character > '9' {
			return false
		}
	}
	return true
}
