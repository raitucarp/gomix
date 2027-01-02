package data_grid

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/theme"
)

type order struct {
	customer string
	total    float64
	placed   time.Time
	status   string
}

var customer = TextColumn("customer", "Customer", func(row order) string { return row.customer }).Sortable().Filterable()

func orders() *Grid[order] {
	return New("orders",
		customer,
		NumberColumn("total", "Total", func(row order) float64 { return row.total }).Sortable().Filterable(),
		DateColumn("placed", "Placed", func(row order) time.Time { return row.placed }).Sortable(),
		BadgeColumn("status", "Status", func(row order) string { return row.status }).Options("open", "paid").
			Palette(func(value string) ui.Palette { return ui.PaletteGreen }).Filterable(),
	).Address("/orders").Caption("Orders").PageSize(2)
}

var rows = []order{
	{"Acme", 42, time.Date(2027, 1, 2, 0, 0, 0, 0, time.UTC), "open"},
	{"Bolt", 7.5, time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC), "paid"},
	{"acorn", 100, time.Date(2026, 12, 30, 0, 0, 0, 0, time.UTC), "open"},
}

func stateOf(query string) State {
	return orders().State(httptest.NewRequest("GET", "/orders?"+query, nil))
}

func TestStateReadsTheRequestAndDropsWhatTheGridCannotShow(t *testing.T) {
	state := stateOf("orders-sort=total&orders-direction=descending&orders-page=2&orders-size=25&orders-filter-customer=ac&orders-filter-placed=2027-01-01")
	if state.SortColumn != "total" || state.Direction != Descending || state.Page != 2 || state.PageSize != 25 {
		t.Errorf("state = %+v", state)
	}
	if state.Filter(customer) != "ac" {
		t.Errorf("customer filter = %q", state.Filter(customer))
	}
	if _, ok := state.Filters["placed"]; ok {
		t.Error("kept a filter of a column that cannot be filtered")
	}
	if !state.SortsBy(NumberColumn("total", "", func(order) float64 { return 0 })) {
		t.Error("SortsBy does not find the sorted column")
	}

	bad := stateOf("orders-sort=nothing&orders-page=-3&orders-size=100000")
	if bad.SortColumn != "" || bad.Page != 1 || bad.PageSize != largestPageSize {
		t.Errorf("out-of-range state kept: %+v", bad)
	}
	if fresh := stateOf(""); fresh.PageSize != 2 || fresh.Direction != Ascending {
		t.Errorf("default state = %+v", fresh)
	}
}

func TestApplyFiltersSortsAndPages(t *testing.T) {
	grid := orders()
	page, total := grid.Apply(rows, stateOf("orders-filter-customer=AC&orders-sort=total&orders-direction=descending"))
	if total != 2 || len(page) != 2 || page[0].customer != "acorn" || page[1].customer != "Acme" {
		t.Errorf("filtered and sorted page = %v of %d", page, total)
	}
	page, total = grid.Apply(rows, stateOf("orders-sort=customer&orders-page=2"))
	if total != 3 || len(page) != 1 || page[0].customer != "Bolt" {
		t.Errorf("second page = %v of %d", page, total)
	}
	if page, _ := grid.Apply(rows, stateOf("orders-filter-status=paid")); len(page) != 1 || page[0].customer != "Bolt" {
		t.Errorf("badge filter = %v", page)
	}
	if page, _ := grid.Apply(rows, stateOf("orders-filter-total=42")); len(page) != 1 || page[0].customer != "Acme" {
		t.Errorf("number filter = %v", page)
	}
	if page, _ := grid.Apply(rows, stateOf("orders-page=9")); len(page) != 0 {
		t.Errorf("page past the end = %v", page)
	}
}

func render(query string) string {
	grid := orders()
	state := grid.State(httptest.NewRequest("GET", "/orders?"+query, nil))
	page, total := grid.Apply(rows, state)
	return grid.Render(state, page, total).Element().Render()
}

func TestSortableHeadingsAreLinksThatSayTheOrder(t *testing.T) {
	html := render("orders-sort=total&orders-direction=ascending")
	for _, want := range []string{
		`aria-sort="ascending"`,
		`href="/orders?orders-direction=descending&amp;orders-size=2&amp;orders-sort=total"`,
		`href="/orders?orders-direction=ascending&amp;orders-size=2&amp;orders-sort=customer"`,
		`data-part="sort-link"`,
		`data-glyph="chevron-up"`,
		"data-numeric",
		`scope="col"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("grid lacks %s:\n%s", want, html)
		}
	}
	if strings.Count(html, "aria-sort=") != 1 {
		t.Errorf("more than one column says it is sorted:\n%s", html)
	}
}

func TestFiltersAreASearchFormThatWorksWithoutJavaScript(t *testing.T) {
	html := render("orders-filter-customer=ac&orders-sort=total")
	for _, want := range []string{
		"<form", `method="get"`, `action="/orders"`, `role="search"`,
		`type="search"`, `name="orders-filter-customer"`, `value="ac"`,
		`type="number"`, `name="orders-filter-total"`,
		"<select", `name="orders-filter-status"`, `value="paid"`,
		`type="hidden"`, `name="orders-sort"`, `name="orders-size"`,
		`type="submit"`,
		`hx-get="/orders"`, `hx-push-url="true"`, "input changed delay:400ms",
		`for="orders-filter-customer"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("filters lack %s:\n%s", want, html)
		}
	}
	if strings.Contains(html, `name="orders-filter-placed"`) {
		t.Error("a column that cannot be filtered has a filter")
	}
}

func TestGridSwapsItselfAndAnnouncesTheRowsShown(t *testing.T) {
	html := render("")
	for _, want := range []string{
		`id="orders"`, `hx-boost:inherited="true"`, `hx-target:inherited="#orders"`, `hx-select:inherited="#orders"`, `hx-swap:inherited="outerHTML"`, `hx-indicator:inherited="#orders"`,
		`role="status"`, `aria-live="polite"`,
		`role="region"`, `aria-label="Orders"`, "<caption",
		"<nav", `href="/orders?orders-page=2&amp;orders-size=2"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("grid lacks %s:\n%s", want, html)
		}
	}
}

func TestEmptyGridSaysSoAcrossEveryColumn(t *testing.T) {
	html := render("orders-filter-customer=zebra")
	if !strings.Contains(html, `colspan="4"`) {
		t.Errorf("empty grid has no row across the columns:\n%s", html)
	}
	if strings.Contains(html, "<nav") {
		t.Error("an empty grid shows pages")
	}
}

func TestRefreshingRecognisesTheGridsOwnRequests(t *testing.T) {
	request := httptest.NewRequest("GET", "/orders", nil)
	if orders().Refreshing(request) {
		t.Error("a plain request counts as a refresh")
	}
	request.Header.Set(requestHeader, "true")
	request.Header.Set("HX-Target", "div#orders")
	if !orders().Refreshing(request) {
		t.Error("the grid's own request does not count as a refresh")
	}
	request.Header.Set("HX-Target", "div#other")
	if orders().Refreshing(request) {
		t.Error("another element's request counts as a refresh")
	}
}

func TestOptionsPassToTheTable(t *testing.T) {
	grid := orders()
	state := stateOf("")
	html := grid.Render(state, rows[:2], 3).VariantOutline().SizeSm().Striped().Interactive().Element().Render()
	for _, want := range []string{`data-variant="outline"`, `data-size="sm"`, `data-striped="true"`, `data-interactive="true"`} {
		if !strings.Contains(html, want) {
			t.Errorf("table lacks %s", want)
		}
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	css := strings.Join(recipe.CSS(theme.Default), "\n")
	for _, want := range []string{".gomix-data-grid", ".htmx-request", "opacity:0.6"} {
		if !strings.Contains(css, want) {
			t.Errorf("recipe lacks %s:\n%s", want, css)
		}
	}
}
