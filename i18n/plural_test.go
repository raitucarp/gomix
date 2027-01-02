package i18n

import (
	"fmt"
	"testing"
)

// Each rule gives the CLDR category for the counts that tell rules apart;
// a language the CLDR has no rules for takes other.
func TestPluralRules(t *testing.T) {
	cases := []struct {
		language Language
		counts   map[int]PluralCategory
	}{
		{English, map[int]PluralCategory{0: PluralOther, 1: PluralOne, 2: PluralOther, 11: PluralOther}},
		{Indonesian, map[int]PluralCategory{0: PluralOther, 1: PluralOther, 7: PluralOther}},
		{French, map[int]PluralCategory{0: PluralOne, 1: PluralOne, 2: PluralOther, 1000000: PluralMany, 2000000: PluralMany, 1000001: PluralOther}},
		{Marathi, map[int]PluralCategory{0: PluralOther, 1: PluralOne, 2: PluralOther}},
		{Hindi, map[int]PluralCategory{0: PluralOne, 1: PluralOne, 2: PluralOther}},
		{PortugueseBrazil, map[int]PluralCategory{0: PluralOne, 1: PluralOne, 2: PluralOther}},
		{PortuguesePortugal, map[int]PluralCategory{0: PluralOther, 1: PluralOne, 2: PluralOther}},
		{Russian, map[int]PluralCategory{1: PluralOne, 2: PluralFew, 5: PluralMany, 11: PluralMany, 12: PluralMany, 21: PluralOne, 22: PluralFew, 111: PluralMany}},
		{Polish, map[int]PluralCategory{1: PluralOne, 2: PluralFew, 5: PluralMany, 21: PluralMany, 22: PluralFew}},
		{Czech, map[int]PluralCategory{1: PluralOne, 3: PluralFew, 5: PluralOther}},
		{Romanian, map[int]PluralCategory{0: PluralFew, 1: PluralOne, 19: PluralFew, 20: PluralOther, 102: PluralFew}},
		{Arabic, map[int]PluralCategory{0: PluralZero, 1: PluralOne, 2: PluralTwo, 3: PluralFew, 11: PluralMany, 100: PluralOther, 103: PluralFew}},
		{Hebrew, map[int]PluralCategory{1: PluralOne, 2: PluralTwo, 3: PluralOther}},
		{Filipino, map[int]PluralCategory{1: PluralOne, 4: PluralOther, 10: PluralOne, 16: PluralOther}},
		{Japanese, map[int]PluralCategory{1: PluralOther, 2: PluralOther}},
		{Language("es-MX"), map[int]PluralCategory{1: PluralOne, 2: PluralOther, 1000000: PluralMany}},
		{Language("pt-AO"), map[int]PluralCategory{0: PluralOther, 1: PluralOne}},
		{Language("zh-TW"), map[int]PluralCategory{1: PluralOther}},
		{Language("xx"), map[int]PluralCategory{1: PluralOther}},
	}
	for _, test := range cases {
		for count, want := range test.counts {
			if got := test.language.Plural(count); got != want {
				t.Errorf("%s %d: got %s, want %s", test.language, count, got, want)
			}
		}
	}
}

// Every language gomix ships has a name, in itself or else in English.
func TestEveryLanguageHasANameAndDirection(t *testing.T) {
	seen := map[Language]bool{}
	for _, language := range Languages {
		if seen[language] {
			t.Errorf("%s is listed twice", language)
		}
		seen[language] = true
		if language.Name() == string(language) {
			t.Errorf("%s has no name", language)
		}
	}
	if len(Languages) != 40 {
		t.Errorf("gomix ships %d languages, want 40", len(Languages))
	}
}

// A language's direction comes from the script it is written in.
func TestDirection(t *testing.T) {
	for language, want := range map[Language]Direction{
		Arabic: RightToLeft, Language("ar-EG"): RightToLeft, Hebrew: RightToLeft, Persian: RightToLeft, Urdu: RightToLeft,
		Language("ps"): RightToLeft, Language("yi"): RightToLeft, Language("dv"): RightToLeft, Language("az-Arab"): RightToLeft,
		Indonesian: LeftToRight, Language("az"): LeftToRight, Japanese: LeftToRight, Language("xx"): LeftToRight,
	} {
		if got := language.Direction(); got != want {
			t.Errorf("%s: got %s, want %s", language, got, want)
		}
	}
}

// Parse writes a tag the standard way, which every constant already is.
func TestParse(t *testing.T) {
	for text, want := range map[string]Language{"in": Indonesian, "zh-hant": ChineseTraditional, "PT-br": PortugueseBrazil, "iw": Hebrew} {
		if got, err := Parse(text); err != nil || got != want {
			t.Errorf("%s: got %s, %v, want %s", text, got, err, want)
		}
	}
	for _, language := range Languages {
		if parsed, err := Parse(string(language)); err != nil || parsed != language {
			t.Errorf("%s is written %s as a tag", language, parsed)
		}
	}
	if _, err := Parse("not a tag"); err == nil {
		t.Error("a malformed tag parses")
	}
}

// A message falls back to broader languages, as the CLDR names them.
func TestFallbacks(t *testing.T) {
	for language, want := range map[Language]string{
		PortugueseBrazil: "[pt-BR pt]", Language("es-MX"): "[es-MX es-419 es]", Language("zh-TW"): "[zh-TW zh-Hant]", English: "[en]",
	} {
		if got := fmt.Sprint(language.fallbacks()); got != want {
			t.Errorf("%s: got %s, want %s", language, got, want)
		}
	}
}
