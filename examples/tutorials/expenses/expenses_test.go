package expenses

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

// Amounts are read with a point or a comma, and refused otherwise.
func TestParseAmount(t *testing.T) {
	for text, want := range map[string]Cents{"12": 1200, "12.5": 1250, "12,50": 1250, " 0.05 ": 5} {
		if got, err := parseAmount(text); err != nil || got != want {
			t.Errorf("%q: want %d, got %d, %v", text, want, got, err)
		}
	}
	for _, text := range []string{"", "12.", "12.505", "-3", "twelve", ".50"} {
		if _, err := parseAmount(text); err == nil {
			t.Errorf("%q: want an error", text)
		}
	}
}

// Months move across years and know their length.
func TestMonth(t *testing.T) {
	january := Month{Year: 2027, Month: time.January}
	if january.Previous() != (Month{2026, time.December}) || january.Code() != "2027-01" || january.Title() != "January 2027" {
		t.Errorf("january: got %v, %s, %s", january.Previous(), january.Code(), january.Title())
	}
	if days := (Month{2028, time.February}).Days(); days != 29 {
		t.Errorf("february 2028: want 29 days, got %d", days)
	}
	if parseMonth("nonsense", january) != january || parseMonth("2026-11", january) != (Month{2026, time.November}) {
		t.Error("parseMonth: wrong month")
	}
}

// The report sums by category and by day and finds the largest category.
func TestReport(t *testing.T) {
	day := func(number int) time.Time { return time.Date(2027, time.January, number, 0, 0, 0, 0, time.UTC) }
	report := NewReport(Month{2027, time.January}, []Expense{
		{day(3), "Shop", Groceries, 1000},
		{day(3), "Bus", Transport, 250},
		{day(9), "Shop", Groceries, 500},
	})
	if report.Count != 3 || report.Total != 1750 || report.ByCategory[Groceries] != 1500 || report.ByDay[2] != 1250 || report.Largest != Groceries {
		t.Errorf("report: got %+v", report)
	}
}

// post sends the form with form.
func post(form url.Values) *http.Request {
	request := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return request
}

// A good form makes the expense; a bad one has a problem on each bad field
// and keeps what was typed.
func TestReadDraft(t *testing.T) {
	good := readDraft(post(url.Values{descriptionField: {" Lunch "}, amountField: {"12,50"}, spentField: {"2027-01-05"}, categoryField: {"Leisure"}}))
	if !good.Valid() || good.Expense.Amount != 1250 || good.Expense.Category != Leisure || good.Expense.Description != "Lunch" {
		t.Errorf("good: got %+v", good)
	}
	bad := readDraft(post(url.Values{amountField: {"0"}, spentField: {"yesterday"}, categoryField: {"Pets"}}))
	if bad.Valid() || bad.DescriptionProblem == "" || bad.AmountProblem == "" || bad.SpentProblem == "" || bad.CategoryProblem == "" || bad.Amount != "0" {
		t.Errorf("bad: got %+v", bad)
	}
}

// The page's month links are written by the route, and the charts carry
// their numbers.
func TestLedger(t *testing.T) {
	page := strings.ReplaceAll(Render(MonthPage(sampleMonth, sampleExpenses(), Draft{})), `"`, "")
	for _, want := range []string{"href=/?month=2026-12", "href=/?month=2027-02", "January 2027", "By category"} {
		if !strings.Contains(page, want) {
			t.Errorf("ledger: want %q in %s", want, page)
		}
	}
}
