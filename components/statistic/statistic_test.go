package statistic

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func TestValueFormats(t *testing.T) {
	for _, test := range []struct {
		value *ValueComponent
		want  string
	}{
		{Value(93540.5), "93,540.5"},
		{Value(1234567), "1,234,567"},
		{Value(0), "0"},
		{Value(93540.5).Currency("USD"), "$93,540.50"},
		{Value(-5).Currency("EUR"), "−€5.00"},
		{Value(1200).Currency("CHF").Decimals(0), "CHF\u00a01,200"},
		{Value(0.126).Percent(), "13%"},
		{Value(0.125).Percent().Decimals(1), "12.5%"},
		{Value(1200).Compact(), "1.2K"},
		{Value(1000).Compact(), "1K"},
		{Value(3400000).Compact(), "3.4M"},
		{Value(999).Compact(), "999"},
		{Value(2500000).Compact().Currency("USD"), "$2.5M"},
		{Value(-0.001).Decimals(2), "0.00"},
		{Value(12.3456).Decimals(2), "12.35"},
	} {
		if got := test.value.Text(); got != test.want {
			t.Errorf("got %q, want %q", got, test.want)
		}
	}
}

func TestStatisticIsADescriptionList(t *testing.T) {
	html := Root(
		Label(element.Text("Revenue")),
		Value(935.4).Currency("USD"),
		HelpText(UpIndicator(element.Text("12%")), element.Text(" since last month")),
	).Element().Render()
	for _, want := range []string{"<dl", `class="gomix-statistic"`, "<dt", ">Revenue</dt>", "<dd", "$935.40", `data-part="help-text"`, `data-palette="green"`, `data-glyph="trend-up"`, "Increased by"} {
		if !strings.Contains(html, want) {
			t.Errorf("statistic lacks %s:\n%s", want, html)
		}
	}
}

func TestValueIsRewrittenWithLaterOptions(t *testing.T) {
	value := Value(1200)
	first := value.Element().Render()
	value.Compact().Unit("users")
	second := value.Element().Render()
	if !strings.Contains(first, "1,200") || !strings.Contains(second, "1.2K") || !strings.Contains(second, `data-part="value-unit"`) || strings.Contains(second, "1,200") {
		t.Errorf("value not rewritten:\n%s\n%s", first, second)
	}
}

func TestDownIndicatorSaysItDecreased(t *testing.T) {
	html := DownIndicator(element.Text("4%")).Label("Churn fell by").Palette(ui.PaletteGreen).Element().Render()
	for _, want := range []string{`data-glyph="trend-down"`, "Churn fell by", `data-palette="green"`} {
		if !strings.Contains(html, want) {
			t.Errorf("indicator lacks %s:\n%s", want, html)
		}
	}
	if strings.Contains(html, "Decreased by") {
		t.Errorf("label did not replace the default words:\n%s", html)
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := Root(Label(element.Text("Users"))).Size(SizeLg).Element().Render()
	short := Root(Label(element.Text("Users"))).SizeLarge().Element().Render()
	if long != short || !strings.Contains(short, `data-size="lg"`) {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
}

func TestGroup(t *testing.T) {
	html := Group(Root(Label(element.Text("A"))), Root(Label(element.Text("B")))).Element().Render()
	if !strings.Contains(html, `class="gomix-statistic-group"`) || strings.Count(html, `class="gomix-statistic"`) != 2 {
		t.Errorf("group:\n%s", html)
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	assertValidRecipe(t, recipe.CSS(theme.Default))
	assertValidRecipe(t, groupRecipe.CSS(theme.Default))
	all := strings.Join(recipe.CSS(theme.Default), "\n")
	for _, want := range []string{".gomix-statistic__value-text", `[data-size="lg"]`, "tabular-nums"} {
		if !strings.Contains(all, want) {
			t.Errorf("recipe CSS lacks %s:\n%s", want, all)
		}
	}
}

// assertValidRecipe fails the test if a rule does not parse as CSS or has a
// declaration without a value.
func assertValidRecipe(t *testing.T, rules []string) {
	t.Helper()
	for _, rule := range rules {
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
