package i18n

import bcp47 "golang.org/x/text/language"

// pluralRuleSet is plural rules several languages share: which category
// each of them takes for a number.
type pluralRuleSet struct {
	languages []Language
	category  func(pluralOperands) PluralCategory
}

// pluralRulesOfLanguage are the rules of each language the Unicode CLDR
// has rules for, by its tag.
var pluralRulesOfLanguage = indexPluralRules()

// indexPluralRules indexes the generated rule sets by language.
func indexPluralRules() map[Language]func(pluralOperands) PluralCategory {
	rules := map[Language]func(pluralOperands) PluralCategory{}
	for _, set := range pluralRuleSets {
		for _, language := range set.languages {
			rules[language] = set.category
		}
	}
	return rules
}

// pluralRule is the rules language follows: its own, else those of the
// broader languages the CLDR falls back to, from pt-AO to pt-PT, else
// those of its base language, from zh-Hant to zh, when the tag names it
// rather than the base being guessed. A language the CLDR has no rules
// for takes other for every number.
func (language Language) pluralRule() func(pluralOperands) PluralCategory {
	if rule, found := pluralRulesOfLanguage[language]; found {
		return rule
	}
	for _, tried := range language.fallbacks() {
		if rule, found := pluralRulesOfLanguage[tried]; found {
			return rule
		}
	}
	if base, confidence := language.tag().Base(); confidence == bcp47.Exact {
		if rule, found := pluralRulesOfLanguage[Language(base.String())]; found {
			return rule
		}
	}
	return otherForEveryNumber
}

// otherForEveryNumber is the rule of a language without plurals, or one
// the CLDR has no rules for.
func otherForEveryNumber(pluralOperands) PluralCategory { return PluralOther }
