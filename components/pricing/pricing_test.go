package pricing

import (
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"

	"strings"
	"testing"

	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func plans() *RootComponent {
	return Root(
		Plan(element.Text("Personal")).
			Action(element.Span(element.Text("Start"))).
			Features(element.Text("Unlimited tasks")).
			Price(element.Text("Free"), element.Text("for ever")),
		Plan(element.Text("Pro")).
			Description(element.Text("For people with many devices.")).
			PriceFor(PeriodMonthly, element.Text("€6"), element.Text("a month")).
			PriceFor(PeriodYearly, element.Text("€60"), element.Text("a year")).
			Features(element.Text("All your devices"), element.Text("Offline mode")).
			Action(element.Span(element.Text("Choose Pro"))).
			Highlighted(element.Text("Most popular")),
	).Switch("billing", element.Text("Billing period"),
		PeriodOption(PeriodMonthly, element.Text("Monthly")),
		PeriodOption(PeriodYearly, element.Text("Yearly")),
	)
}

func TestPricingWritesPlansAndSwitch(t *testing.T) {
	html := plans().Element().Render()
	for _, want := range []string{
		"<fieldset", "<legend", "Billing period", `type="radio"`, `name="billing"`,
		`value="monthly"`, `value="yearly"`, "checked", "<h3", "gomix-pricing__plan-name",
		`data-period="monthly"`, `data-period="yearly"`, "data-highlighted", "Most popular",
		"<ul", "gomix-pricing__feature", `aria-hidden="true"`, "gomix-pricing__action",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("pricing lacks %s:\n%s", want, html)
		}
	}
	if strings.Count(html, "checked") != 1 {
		t.Error("more than one period is chosen")
	}
	if strings.Index(html, "checked") > strings.Index(html, `value="yearly"`) {
		t.Error("the first option is not the one chosen")
	}
	if strings.Index(html, "<fieldset") > strings.Index(html, "gomix-pricing__plans") {
		t.Error("the switch is not above the plans")
	}
}

// A plan's parts keep their order whatever the order of the calls.
func TestPlanPartsKeepTheirOrder(t *testing.T) {
	personal := plans().plans[0].Element().Render()
	order := []string{"Personal", "gomix-pricing__price", "gomix-pricing__features", "gomix-pricing__action"}
	for index := 1; index < len(order); index++ {
		if strings.Index(personal, order[index-1]) > strings.Index(personal, order[index]) {
			t.Errorf("%s comes after %s:\n%s", order[index-1], order[index], personal)
		}
	}
	if strings.Contains(personal, "data-highlighted") {
		t.Error("a plan not highlighted is marked")
	}
}

// A pricing section without a switch writes no radio buttons.
func TestNoSwitchWithoutOptions(t *testing.T) {
	if html := Root(Plan(element.Text("Pro")).Price(element.Text("€6"), element.Text("a month"))).Element().Render(); strings.Contains(html, "<fieldset") {
		t.Errorf("a switch was written:\n%s", html)
	}
}

// The stylesheet hides the prices of every period the switch offers, by
// the names Go writes.
func TestStylesheetNamesEachPeriod(t *testing.T) {
	for _, period := range []Period{PeriodMonthly, PeriodYearly} {
		if !strings.Contains(stylesheet, `[value="`+string(period)+`"]:checked`) || !strings.Contains(stylesheet, `[data-period="`+string(period)+`"]`) {
			t.Errorf("stylesheet.css does not show the prices of %s", period)
		}
	}
	for _, name := range []string{partPrice, partOption, partOptionInput, periodAttribute} {
		if !strings.Contains(stylesheet, name) {
			t.Errorf("stylesheet.css does not name %s", name)
		}
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	checkCSS(t, append(recipe.CSS(theme.Default), stylesheet))
}

// checkCSS fails on any rule that does not parse or holds an empty
// declaration.
func checkCSS(t *testing.T, rules []string) {
	t.Helper()
	for _, rule := range rules {
		if strings.Contains(rule, "pxpx") || strings.Contains(rule, "%!") {
			t.Errorf("malformed value in %q", rule)
		}
		lexer := css.NewParser(parse.NewInputString(rule), false)
		for {
			grammar, _, data := lexer.Next()
			if grammar == css.ErrorGrammar {
				if err := lexer.Err(); err != nil && err.Error() != "EOF" {
					t.Errorf("invalid CSS %q: %v", rule, err)
				}
				break
			}
			if grammar == css.DeclarationGrammar && len(lexer.Values()) == 0 {
				t.Errorf("empty declaration %s in %q", data, rule)
			}
		}
	}
}
