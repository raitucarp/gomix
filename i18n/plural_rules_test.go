package i18n

import (
	"strconv"
	"strings"
	"testing"
)

// pluralRuleSample is the CLDR's sample numbers of a plural category of
// a language, as plural_rule_samples_test.go lists them.
type pluralRuleSample struct {
	language           Language
	category           PluralCategory
	integers, decimals string
}

// Every language takes, for each of the CLDR's sample numbers, the
// category the CLDR lists the number under: whole numbers through Plural,
// numbers with a fraction or written compactly through the rules'
// operands.
func TestPluralRulesTakeTheCategoriesOfTheCLDRSamples(t *testing.T) {
	checked := 0
	for _, sample := range pluralRuleSamples {
		rule, found := pluralRulesOfLanguage[sample.language]
		if !found {
			t.Errorf("%s has no rules", sample.language)
			continue
		}
		for _, number := range append(expandSamples(t, sample.integers), expandSamples(t, sample.decimals)...) {
			checked++
			if got := rule(operandsOf(t, number)); got != sample.category {
				t.Errorf("%s %s: got %s, want %s", sample.language, number, got, sample.category)
			}
			if count, err := strconv.Atoi(number); err == nil {
				if got := sample.language.Plural(count); got != sample.category {
					t.Errorf("%s Plural(%d): got %s, want %s", sample.language, count, got, sample.category)
				}
			}
		}
	}
	if checked < 10000 {
		t.Errorf("checked only %d sample numbers", checked)
	}
}

// Every language gomix speaks has the CLDR's rules, its own or its base
// language's, rather than other for every number.
func TestEveryLanguageHasItsPluralRules(t *testing.T) {
	sampled := map[Language]bool{}
	for _, sample := range pluralRuleSamples {
		sampled[sample.language] = true
	}
	for _, language := range Languages {
		if !sampled[language] && !sampled[language.Base()] {
			t.Errorf("%s has no plural rules in the CLDR", language)
		}
	}
}

// expandSamples lists the numbers of samples such as 0, 2~4, 1.0~1.2,
// 1c6, …: a range holds every number from its first to its last, by the
// smallest step its digits show.
func expandSamples(t *testing.T, samples string) []string {
	t.Helper()
	var numbers []string
	for _, item := range strings.Split(samples, ",") {
		item = strings.TrimSpace(item)
		if item == "" || item == "…" {
			continue
		}
		first, last, isRange := strings.Cut(item, "~")
		if !isRange {
			numbers = append(numbers, item)
			continue
		}
		_, fraction, _ := strings.Cut(first, ".")
		digits := len(fraction)
		from, fromErr := strconv.ParseInt(strings.Replace(first, ".", "", 1), 10, 64)
		to, toErr := strconv.ParseInt(strings.Replace(last, ".", "", 1), 10, 64)
		if fromErr != nil || toErr != nil || from > to {
			t.Fatalf("unreadable sample range %q", item)
		}
		for scaled := from; scaled <= to; scaled++ {
			written := strconv.FormatInt(scaled, 10)
			if digits > 0 {
				written = strings.Repeat("0", max(0, digits+1-len(written))) + written
				written = written[:len(written)-digits] + "." + written[len(written)-digits:]
			}
			numbers = append(numbers, written)
		}
	}
	return numbers
}

// operandsOf reads a sample number such as 1.50 or 1.2c6 as the rules'
// operands; an exponent moves the decimal point, so 1.2c6 is the integer
// 1200000.
func operandsOf(t *testing.T, number string) pluralOperands {
	t.Helper()
	mantissa, exponentText, compact := strings.Cut(number, "c")
	exponent := 0
	if compact {
		var err error
		if exponent, err = strconv.Atoi(exponentText); err != nil {
			t.Fatalf("unreadable sample %q", number)
		}
	}
	integerDigits, fractionDigits, _ := strings.Cut(mantissa, ".")
	shift := min(exponent, len(fractionDigits))
	integerDigits += fractionDigits[:shift] + strings.Repeat("0", exponent-shift)
	fractionDigits = fractionDigits[shift:]
	operands := pluralOperands{fractionDigits: len(fractionDigits), exponent: exponent}
	var err error
	if operands.integer, err = strconv.ParseInt(integerDigits, 10, 64); err != nil {
		t.Fatalf("unreadable sample %q", number)
	}
	significant := strings.TrimRight(fractionDigits, "0")
	operands.significantFractionDigits = len(significant)
	if fractionDigits != "" {
		operands.fraction, _ = strconv.ParseInt(fractionDigits, 10, 64)
	}
	if significant != "" {
		operands.significantFraction, _ = strconv.ParseInt(significant, 10, 64)
	}
	return operands
}
