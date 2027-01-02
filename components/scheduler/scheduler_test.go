package scheduler

import (
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/i18n"
	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

// at is a moment of March 2026 in UTC.
func at(day, hour, minute int) time.Time {
	return time.Date(2026, time.March, day, hour, minute, 0, 0, time.UTC)
}

// address writes the links the tests' schedulers carry.
func address(view View, date time.Time) string {
	return "/calendar?view=" + string(view) + "&date=" + date.Format(time.DateOnly)
}

func planner() *RootComponent {
	return Root(
		Event("Stand-up", at(5, 9, 0), at(5, 9, 15), element.Text("Room 4")),
		Event("Company holiday", at(6, 0, 0), at(6, 0, 0)).AllDay().Palette(ui.PaletteTeal),
		Event("Conference", at(4, 13, 0), at(5, 17, 0)).Link("/conference"),
	).Date(at(5, 0, 0)).Today(at(5, 0, 0)).LinkTo(address)
}

func assertHas(t *testing.T, markup string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(markup, want) {
			t.Errorf("lacks %s", want)
		}
	}
}

func TestTheWeekStartsOnThePageLanguagesFirstDay(t *testing.T) {
	english := planner().Element().RenderIn(i18n.English)
	german := planner().Element().RenderIn(i18n.German)
	assertHas(t, english, ">Su 1</span>", "Sunday, 1 March 2026", ">March 2026</h2>")
	assertHas(t, german, ">Mo 2</span>", "Montag, 2. März 2026", ">März 2026</h2>")
	if strings.Contains(german, ">Su 1</span>") || strings.Contains(german, "data-gomix-localize") {
		t.Error("the German week kept the English rendering")
	}
	monday := planner().FirstDayOfWeek(time.Monday).Element().RenderIn(i18n.English)
	assertHas(t, monday, ">Mo 2</span>")
}

func TestTheWeekIsATableNamedByItsHeading(t *testing.T) {
	markup := planner().Element().RenderIn(i18n.English)
	assertHas(t, markup,
		`id="scheduler-heading"`, `aria-labelledby="scheduler-heading"`, `scope="col"`,
		`aria-current="date"`, `data-today=""`, `data-view="week"`,
		`aria-hidden="true">Th 5</span>`, "Thursday, 5 March 2026",
		`href="/calendar?view=day&amp;date=2026-03-05"`,
		">Stand-up</span>", `href="/conference"`, `data-continued=""`,
		`data-all-day=""`, `data-palette="teal"`, ">All day<",
	)
	if strings.Contains(markup, "Room 4") {
		t.Error("the week view shows the events' details")
	}
}

func TestTheToolbarLinksThroughTimeAndViews(t *testing.T) {
	markup := planner().Element().RenderIn(i18n.English)
	assertHas(t, markup,
		`href="/calendar?view=week&amp;date=2026-02-26"`, ">Previous week</a>",
		`href="/calendar?view=week&amp;date=2026-03-12"`, ">Next week</a>",
		`href="/calendar?view=week&amp;date=2026-03-05"`, ">Today</a>",
		`role="group"`, `aria-label="Calendar view"`, `aria-current="page"`,
		`href="/calendar?view=month&amp;date=2026-03-05"`, ">Month</a>",
	)
	plain := Root().Date(at(5, 0, 0)).Element().RenderIn(i18n.English)
	if strings.Contains(plain, "<a ") {
		t.Error("a scheduler without LinkTo rendered links")
	}
}

func TestTheDayViewListsEventsWithTheirDetails(t *testing.T) {
	markup := planner().View(ViewDay).Element().RenderIn(i18n.German)
	assertHas(t, markup, ">Donnerstag, 5. März 2026</h2>", "Room 4", ">Stand-up</span>", ">Vorheriger Tag</a>")
	if strings.Index(markup, "Conference") > strings.Index(markup, "Stand-up") {
		t.Error("the day's events are not in order of their start")
	}
	if count := strings.Count(markup, "Room 4"); count != 1 {
		t.Errorf("the detail is shown %d times", count)
	}
	empty := planner().View(ViewDay).Date(at(20, 0, 0)).Element().RenderIn(i18n.English)
	assertHas(t, empty, `data-part="empty"`, "No events")
}

func TestTheMonthViewFillsItsWeeksAndFoldsBusyDays(t *testing.T) {
	busy := []*EventComponent{}
	for hour := range 5 {
		busy = append(busy, Event("Meeting", at(10, 9+hour, 0), at(10, 10+hour, 0)))
	}
	markup := Root(busy...).View(ViewMonth).Date(at(10, 0, 0)).Today(at(5, 0, 0)).LinkTo(address).Element().RenderIn(i18n.English)
	assertHas(t, markup, `data-outside-month=""`, ">March 2026</h2>", "3 more", `data-part="more"`, ">Previous month</a>",
		`aria-hidden="true">Su</span>`, ">Sunday</span>")
	if count := strings.Count(markup, ">Meeting</span>"); count != monthLimit-1 {
		t.Errorf("the busy day shows %d events, want %d", count, monthLimit-1)
	}
	if count := strings.Count(markup, "<tr"); count != 6 {
		t.Errorf("March 2026 from Sunday has %d rows with its header, want 6", count)
	}
}

func TestReadViewAndDate(t *testing.T) {
	query := url.Values{"view": {"month"}, "date": {"2026-03-05"}}
	if view := ReadView(query, ViewWeek); view != ViewMonth {
		t.Errorf("view %q", view)
	}
	if view := ReadView(url.Values{"view": {"year"}}, ViewWeek); view != ViewWeek {
		t.Errorf("an unknown view read as %q", view)
	}
	if date := ReadDate(query, time.UTC, time.Time{}); !date.Equal(at(5, 0, 0)) {
		t.Errorf("date %v", date)
	}
	if date := ReadDate(url.Values{"date": {"soon"}}, time.UTC, at(1, 0, 0)); !date.Equal(at(1, 0, 0)) {
		t.Errorf("a bad date read as %v", date)
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	for _, rule := range recipe.CSS(theme.Default) {
		parser := css.NewParser(parse.NewInputString(rule), false)
		for {
			kind, _, _ := parser.Next()
			if kind == css.ErrorGrammar {
				t.Fatalf("invalid CSS: %s: %v", rule, parser.Err())
			}
			if kind == css.ErrorGrammar || parser.Err() != nil {
				break
			}
		}
	}
}

func TestShortcutsChooseTheSameViewsAsOptions(t *testing.T) {
	for view, scheduler := range map[View]*RootComponent{
		ViewDay: Root().ViewDay(), ViewWeek: Root().ViewWeek(), ViewMonth: Root().ViewMonth(),
	} {
		if want := `data-view="` + string(view) + `"`; !strings.Contains(scheduler.Element().RenderIn(i18n.English), want) {
			t.Errorf("shortcut for %s lacks %s", view, want)
		}
	}
}
