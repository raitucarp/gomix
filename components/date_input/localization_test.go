package dateinput

import (
	"regexp"
	"strings"
	"testing"

	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/components/internal/messages"
	"github.com/raitucarp/gomix/i18n"
)

// segmentOrder lists the segments of a rendered input, in order.
func segmentOrder(html string) string {
	var names []string
	for _, match := range regexp.MustCompile(`data-segment="([a-z]+)"`).FindAllStringSubmatch(html, -1) {
		names = append(names, match[1])
	}
	return strings.Join(names, "-")
}

// A segmented input without an order takes the order, separator and
// placeholders of the page's language.
func TestSegmentsFollowThePageLanguage(t *testing.T) {
	for _, test := range []struct {
		language i18n.Language
		order    Order
		want     []string
	}{
		{i18n.English, MonthDayYear, []string{">mm</span>", ">dd</span>", ">yyyy</span>", `aria-hidden="true">/</span>`}},
		{"en-GB", DayMonthYear, []string{">dd</span>", `aria-hidden="true">/</span>`}},
		{i18n.Indonesian, DayMonthYear, []string{">hh</span>", ">bb</span>", ">tttt</span>"}},
		{i18n.German, DayMonthYear, []string{">TT</span>", ">MM</span>", ">JJJJ</span>", `aria-hidden="true">.</span>`, `aria-label="Tag"`, "&#34;TT&#34;"}},
		{i18n.Japanese, YearMonthDay, []string{">年</span>", ">月</span>", ">日</span>", `aria-hidden="true">/</span>`}},
		{i18n.ChineseSimplified, YearMonthDay, []string{">年</span>"}},
		{i18n.Arabic, DayMonthYear, []string{">يوم</span>", ">شهر</span>", ">سنة</span>"}},
		{"es-MX", DayMonthYear, []string{">aaaa</span>"}},
	} {
		html := Root("start").Label("Start").Segmented().Element().RenderIn(test.language)
		if got := segmentOrder(html); got != string(test.order) {
			t.Errorf("%s input has segments %s, want %s", test.language, got, test.order)
		}
		for _, want := range test.want {
			if !strings.Contains(html, want) {
				t.Errorf("%s input lacks %s:\n%s", test.language, want, html)
			}
		}
		if strings.Contains(html, "data-gomix-localize") || strings.Contains(html, `for="gomix-date-input-start"`) {
			t.Errorf("%s input keeps its localizer's mark or points its label at the group:\n%s", test.language, html)
		}
	}
}

// shownText is what an input shows, its segments and the text between
// and after them.
func shownText(html string) string {
	var shown strings.Builder
	for _, match := range regexp.MustCompile(`data-part="(?:segment|separator)"[^>]*>([^<]*)<`).FindAllStringSubmatch(html, -1) {
		shown.WriteString(match[1])
	}
	return shown.String()
}

// An empty input reads as the language writes a date, in its own letters,
// as the Unicode CLDR names the date's fields: év, hónap, nap in
// Hungarian, an, lună, zi in Romanian, vuosi, kuukausi, päivä in Finnish.
func TestEmptyInputReadsAsTheLanguageWritesADate(t *testing.T) {
	for language, want := range map[i18n.Language]string{
		i18n.English:   "mm/dd/yyyy",
		i18n.German:    "TT.MM.JJJJ",
		i18n.Hungarian: "éééé. hh. nn.",
		i18n.Romanian:  "zz.ll.aaaa",
		i18n.Finnish:   "pp.kk.vvvv",
		i18n.Korean:    "연도. 월. 일.",
		i18n.Czech:     "dd. mm. rrrr",
	} {
		if got := shownText(Root("start").Segmented().Element().RenderIn(language)); got != want {
			t.Errorf("empty %s input reads %q, want %q", language, got, want)
		}
	}
	if got := shownText(Root("start").Segmented().Separator("/").Element().RenderIn(i18n.Hungarian)); got != "éééé/hh/nn" {
		t.Errorf("Hungarian input with a chosen separator reads %q, want no ending", got)
	}
}

// A chosen order and separator, the value and the states stay in the
// page's language.
func TestChosenOrderAndStatesStayInThePageLanguage(t *testing.T) {
	html := Root("birthday").Label("Birthday").OrderYearMonthDay().Separator("-").DefaultValue(fifthOfMarch).
		Min(fifthOfMarch).Required().Invalid().ReadOnly().SizeLarge().Unsubmitted().Element().RenderIn(i18n.German)
	if got := segmentOrder(html); got != string(YearMonthDay) {
		t.Errorf("segments are %s", got)
	}
	for _, want := range []string{`aria-hidden="true">-</span>`, ">2026</span>", `aria-required="true"`, `aria-readonly="true"`, `aria-invalid="true"`,
		`data-size="lg"`, "data-invalid", `aria-labelledby="gomix-date-input-birthday-label"`, ">Birthday</label>", `value="2026-03-05"`,
		`data-message-empty="{&#34;forms&#34;:{&#34;other&#34;:&#34;Leer&#34;}}"`} {
		if !strings.Contains(html, want) {
			t.Errorf("German input lacks %s:\n%s", want, html)
		}
	}
	if strings.Contains(html, `name="birthday"`) {
		t.Error("unsubmitted input submits in German")
	}
}

// The browser's own input follows the reader's settings and takes no
// localizer.
func TestNativeInputTakesNoLocalizer(t *testing.T) {
	if html := Root("start").Element().Render(); strings.Contains(html, "data-gomix-localize") {
		t.Errorf("native input waits for a localizer:\n%s", html)
	}
}

// A translated label and accessible name are said in the page's
// language, on the browser's own input and on the segments alike.
func TestTranslatedNamesFollowThePageLanguage(t *testing.T) {
	for _, test := range []struct {
		input *RootComponent
		want  []string
	}{
		{Root("start").LabelTranslation(messages.Messages.ChooseDate()), []string{`for="gomix-date-input-start">Datum wählen</label>`, `type="date"`}},
		{Root("start").AccessibleNameTranslation(messages.Messages.ChooseDate()), []string{`type="date"`, `aria-label="Datum wählen"`}},
		{Root("start").LabelTranslation(messages.Messages.ChooseDate()).Segmented(), []string{`>Datum wählen</label>`, `aria-labelledby="gomix-date-input-start-label"`, `aria-label="Tag"`}},
		{Root("start").Segmented().AccessibleNameTranslation(messages.Messages.ChooseDate()), []string{`role="group" aria-label="Datum wählen"`, ">TT</span>"}},
	} {
		html := test.input.Element().RenderIn(i18n.German)
		for _, want := range test.want {
			if !strings.Contains(html, want) {
				t.Errorf("German date input lacks %s:\n%s", want, html)
			}
		}
		if strings.Contains(html, "Choose a date") {
			t.Errorf("German date input keeps English words:\n%s", html)
		}
	}
}

// The script announces an empty segment through the page's words.
func TestScriptSaysEmptyInThePageLanguage(t *testing.T) {
	if err := behavior.CheckMessages(scripts, dateInputData, emptyMessage); err != nil {
		t.Error(err)
	}
	if len(languageOrders) != len(i18n.Languages)+1 {
		t.Errorf("%d orders for %d languages and British English", len(languageOrders), len(i18n.Languages))
	}
}
