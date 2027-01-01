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
