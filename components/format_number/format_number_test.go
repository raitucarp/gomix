package formatnumber

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func TestFormatsLikeIntlNumberFormat(t *testing.T) {
	cases := []struct {
		number *RootComponent
		want   string
	}{
		{Root(1234.5), "1,234.5"},
		{Root(1234.5678), "1,234.568"},
		{Root(1.005).MaximumFractionDigits(2), "1.01"},
		{Root(2.5).MaximumFractionDigits(0), "3"},
		{Root(7).MinimumFractionDigits(2), "7.00"},
		{Root(1234567.891).NoGrouping(), "1234567.891"},
		{Root(0.256).Percent(), "26%"},
		{Root(0.256).Percent().MaximumFractionDigits(1), "25.6%"},
		{Root(-1234.567).Currency(UnitedStatesDollar), "-$1,234.57"},
		{Root(1234).Currency(SwissFranc), "CHF\u00a01,234.00"},
		{Root(1500).Currency(JapaneseYen), "¥1,500"},
		{Root(1234.5).Currency(UnitedStatesDollar).CurrencyDisplay(CurrencyDisplayCode), "USD\u00a01,234.50"},
		{Root(1999.99).Currency(Euro).Locale(German), "1.999,99\u00a0€"},
		{Root(1500).Currency(JapaneseYen).Locale(Japanese), "￥1,500"},
		{Root(1234.56).Currency(IndonesianRupiah).Locale(Indonesian), "Rp\u00a01.234,56"},
		{Root(1234.56).Currency(BrazilianReal).Locale(BrazilianPortuguese), "R$\u00a01.234,56"},
		{Root(1234.5).Locale(French), "1\u202f234,5"},
		{Root(0.5).Percent().Locale(French), "50\u202f%"},
		{Root(1234).Locale(Spanish), "1234"},
		{Root(12345).Locale(Spanish), "12.345"},
		{Root(1234.5).Locale("de-AT"), "1.234,5"},
		{Root(1234.5).Locale("sv-SE"), "1,234.5"},
		{Root(1234).Notation(NotationCompact), "1.2K"},
		{Root(12345).Notation(NotationCompact), "12K"},
		{Root(1_500_000).Notation(NotationCompact), "1.5M"},
		{Root(999_950).Notation(NotationCompact), "1M"},
		{Root(999).Notation(NotationCompact), "999"},
		{Root(1234).Notation(NotationCompact).CompactDisplay(CompactDisplayLong), "1.2 thousand"},
		{Root(2_500_000).Notation(NotationCompact).Locale(German), "2,5\u00a0Mio."},
		{Root(1234).Notation(NotationCompact).Locale(German), "1.234"},
		{Root(1_200_000).Notation(NotationCompact).Locale(Japanese), "120万"},
		{Root(2_000_000).Notation(NotationCompact).CompactDisplay(CompactDisplayLong).Locale(French), "2 millions"},
		{Root(123456).Notation(NotationScientific), "1.235E5"},
		{Root(123456).Notation(NotationEngineering), "123.456E3"},
		{Root(0.00042).Notation(NotationScientific), "4.2E-4"},
		{Root(5).SignDisplay(SignDisplayAlways), "+5"},
		{Root(0).SignDisplay(SignDisplayExceptZero), "0"},
		{Root(-0.001).MaximumFractionDigits(0).SignDisplay(SignDisplayNegative), "0"},
		{Root(16).Unit(KilometerPerHour), "16 km/h"},
		{Root(16).Unit(KilometerPerHour).UnitDisplay(UnitDisplayLong), "16 kilometers per hour"},
		{Root(1).Unit(Kilometer).UnitDisplay(UnitDisplayLong), "1 kilometer"},
		{Root(20).Unit(Celsius), "20°C"},
		{Root(20).Unit(Celsius).Locale(German), "20\u00a0°C"},
		{Root(5).Unit(Megabyte).Locale(French), "5 Mo"},
	}
	for _, test := range cases {
		if got := test.number.String(); got != test.want {
			t.Errorf("got %q, want %q", got, test.want)
		}
	}
}

func TestRendersADataElementWithTheMachineValue(t *testing.T) {
	html := Root(1234.5).Element().Render()
	for _, want := range []string{"<data", `value="1234.5"`, `class="gomix-format-number"`, ">1,234.5</data>"} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s:\n%s", want, html)
		}
	}
}

func TestRefreshFormatsAgainInTheBrowser(t *testing.T) {
	html := Root(0.25).Percent().Locale(German).Refresh().Element().Render()
	for _, want := range []string{`x-data="gomixFormatNumber(`, `&#34;locale&#34;:&#34;de-DE&#34;`, `&#34;style&#34;:&#34;percent&#34;`} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s:\n%s", want, html)
		}
	}
	reader := Root(0.25).ReaderLocale().Element().Render()
	if strings.Contains(reader, "locale") || !strings.Contains(reader, "gomixFormatNumber") {
		t.Errorf("reader locale should leave the locale to the browser:\n%s", reader)
	}
	if plain := Root(0.25).Element().Render(); strings.Contains(plain, "x-data") {
		t.Errorf("a number without refresh needs no script:\n%s", plain)
	}
}

func TestShortcutsSetTheSameOptions(t *testing.T) {
	pairs := [][2]*RootComponent{
		{Root(1).Locale(German).Currency(Euro), Root(1).LocaleGerman().CurrencyEuro()},
		{Root(1).Unit(Kilometer).UnitDisplay(UnitDisplayLong), Root(1).UnitKilometer().UnitDisplayLong()},
		{Root(1).Notation(NotationCompact).CompactDisplay(CompactDisplayLong), Root(1).NotationCompact().CompactDisplayLong()},
		{Root(1).SignDisplay(SignDisplayAlways).Tabular(), Root(1).SignDisplayAlways().Tabular()},
	}
	for _, pair := range pairs {
		if long, short := pair[0].Element().Render(), pair[1].Element().Render(); long != short {
			t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
		}
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	for _, rule := range recipe.CSS(theme.Default) {
		if strings.Contains(rule, ":;") || strings.Contains(rule, ":}") {
			t.Errorf("empty declaration in %q", rule)
		}
		lexer := css.NewParser(parse.NewInputString(rule), false)
		for {
			grammar, _, _ := lexer.Next()
			if grammar == css.ErrorGrammar {
				if err := lexer.Err(); err != nil && err.Error() != "EOF" {
					t.Errorf("invalid CSS %q: %v", rule, err)
				}
				break
			}
		}
	}
	all := strings.Join(recipe.CSS(theme.Default), "\n")
	for _, want := range []string{"white-space:nowrap", "font-variant-numeric:tabular-nums"} {
		if !strings.Contains(all, want) {
			t.Errorf("recipe CSS lacks %s:\n%s", want, all)
		}
	}
}

func TestScriptDefinesTheBehaviour(t *testing.T) {
	if err := behavior.CheckScript(scripts, formatNumberData); err != nil {
		t.Error(err)
	}
}
