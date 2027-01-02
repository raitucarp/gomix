package datepicker

import (
	"regexp"
	"strings"
	"testing"

	"github.com/raitucarp/gomix/i18n"
)

// A picker without a locale or an order takes them from the page's
// language: the inputs write the date as it does, and the calendar names
// its months and starts its weeks as it does.
func TestPickerFollowsThePageLanguage(t *testing.T) {
	for _, test := range []struct {
		language i18n.Language
		first    string
		want     []string
	}{
		{i18n.English, "month", []string{">March 2026</div>", `aria-hidden="true">/</span>`, `data-date="2026-03-01"`}},
		{i18n.German, "day", []string{">März 2026</div>", `aria-hidden="true">.</span>`, `data-date="2026-02-23"`, `aria-label="Zeitraum wählen"`}},
		{i18n.Japanese, "year", []string{">2026年3月</div>", ">2026</span>"}},
	} {
		html := Root("stay").Today(march(1)).DefaultValue(march(5)).Range().Element().RenderIn(test.language)
		segments := regexp.MustCompile(`data-segment="([a-z]+)"`).FindAllStringSubmatch(html, -1)
		if len(segments) != 6 || segments[0][1] != test.first || segments[3][1] != test.first {
			t.Errorf("%s picker has segments %v", test.language, segments)
		}
		for _, want := range test.want {
			if !strings.Contains(html, want) {
				t.Errorf("%s picker lacks %s", test.language, want)
			}
		}
		if strings.Contains(html, "data-gomix-localize") {
			t.Errorf("%s picker keeps a localizer's mark", test.language)
		}
	}
}

// The picker names its inputs, its buttons and its calendar in the page's
// language, with its label where it has one.
func TestPickerNamesFollowThePageLanguage(t *testing.T) {
	labelled := Root("stay").Label("Aufenthalt").Today(march(1)).Range().Element().RenderIn(i18n.German)
	unlabelled := Root("arrival").Today(march(1)).Element().RenderIn(i18n.German)
	for html, wants := range map[string][]string{
		labelled:   {`aria-label="Aufenthalt, Startdatum"`, `aria-label="Aufenthalt, Enddatum"`, `aria-label="Vorheriger Monat"`, `aria-label="Zeitraum wählen"`},
		unlabelled: {`role="group" aria-label="Datum"`, `aria-label="Datum wählen"`, `aria-label="Sonntag, 1. März 2026"`},
	} {
		for _, want := range wants {
			if !strings.Contains(html, want) {
				t.Errorf("German picker lacks %s:\n%s", want, html)
			}
		}
	}
	english := []string{"Start date", "End date", "Previous month", "Next month", "Choose a date", "Choose dates", "Sunday"}
	for _, language := range i18n.Languages {
		if language.Base() == i18n.English.Base() {
			continue
		}
		html := Root("stay").Label("Stay").Today(march(1)).Range().Element().RenderIn(language) +
			Root("arrival").Today(march(1)).Element().RenderIn(language)
		for _, word := range english {
			if strings.Contains(html, word) {
				t.Errorf("%s picker says %s in English", language, word)
			}
		}
	}
}
