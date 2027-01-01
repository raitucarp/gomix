package cafe

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/element"
)

// Every language the site speaks has every message.
func TestEveryLanguageHasEveryMessage(t *testing.T) {
	catalog := Messages.Catalog()
	for _, language := range languages {
		if missing := catalog.Missing(language); len(missing) > 0 {
			t.Errorf("%s lacks %v", language, missing)
		}
	}
}

// saidIn renders a component with its phrases said in the language.
func saidIn(component IsComponent, language Language) string {
	element.TranslateNode(component.Element().GetNode(), language)
	return strings.ReplaceAll(Render(component), `"`, "")
}

// A price is written with the language's separators and in its message.
func TestPricesFollowTheLanguage(t *testing.T) {
	dish := menu[0].Dishes[0]
	for language, want := range map[Language]string{
		LanguageEnglish:    "Rp 28,000",
		LanguageIndonesian: "Rp 28.000",
		LanguageJapanese:   "28,000ルピア",
	} {
		if card := saidIn(DishCard(dish, language), language); !strings.Contains(card, want) {
			t.Errorf("%s: want %q in %s", language, want, card)
		}
	}
}

// The plural form follows the language's rules.
func TestDishesTodayCounts(t *testing.T) {
	for count, want := range map[int]string{1: "1 dish on the menu today", 6: "6 dishes on the menu today"} {
		if got := Messages.DishesToday(count).In(LanguageEnglish); got != want {
			t.Errorf("%d: got %q, want %q", count, got, want)
		}
	}
	if got := Messages.DishesToday(1).In(LanguageIndonesian); got != "1 hidangan di menu hari ini" {
		t.Errorf("Indonesian: got %q", got)
	}
}

// The switcher links to the page in every language, each named in itself
// and marked with its language, with the current one marked.
func TestLanguageSwitcher(t *testing.T) {
	switcher := saidIn(SampleSwitcher(), LanguageIndonesian)
	for _, want := range []string{
		"<nav", "Bahasa",
		"href=/menu/ hreflang=en lang=en", "English",
		"href=/id/menu/ hreflang=id lang=id aria-current=page", "Indonesia",
		"href=/ja/menu/ hreflang=ja lang=ja", "日本語",
	} {
		if !strings.Contains(switcher, want) {
			t.Errorf("want %q in %s", want, switcher)
		}
	}
}
