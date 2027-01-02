package main

import (
	"fmt"
	"strings"
)

// categories are the CLDR's plural categories, in the order a rule set
// tries them, with the i18n constant naming each; other is what is left.
var categories = []struct{ key, expression string }{
	{"zero", "PluralZero"},
	{"one", "PluralOne"},
	{"two", "PluralTwo"},
	{"few", "PluralFew"},
	{"many", "PluralMany"},
}

// ruleSet is plural rules several languages share, such as English's
// and German's.
type ruleSet struct {
	// languages are the tags of the languages that follow the rules.
	languages []string
	// cases are the categories the rules name but other, in the order
	// they are tried.
	cases []ruleCase
}

// ruleCase is when a rule set takes a category, as a Go expression over
// the operands.
type ruleCase struct {
	category, condition string
}

// groupRuleSets groups the languages whose rules are the same, in the
// order of the first language of each.
func groupRuleSets(languages []languageRules) ([]ruleSet, error) {
	var sets []ruleSet
	indexOfRules := map[string]int{}
	for _, language := range languages {
		var cases []ruleCase
		var key strings.Builder
		for _, category := range categories {
			rule, found := language.categories[category.key]
			if !found {
				continue
			}
			condition, err := goCondition(rule.condition)
			if err != nil {
				return nil, fmt.Errorf("%s %s: %w", language.tag, category.key, err)
			}
			cases = append(cases, ruleCase{category.expression, condition})
			fmt.Fprintf(&key, "%s:%s;", category.key, rule.condition)
		}
		if index, found := indexOfRules[key.String()]; found {
			sets[index].languages = append(sets[index].languages, language.tag)
			continue
		}
		indexOfRules[key.String()] = len(sets)
		sets = append(sets, ruleSet{languages: []string{language.tag}, cases: cases})
	}
	return sets, nil
}
