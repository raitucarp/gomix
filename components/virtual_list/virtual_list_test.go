package virtual_list

import (
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/i18n"
	"github.com/raitucarp/gomix/theme"
)

func assertHas(t *testing.T, html string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(html, want) {
			t.Errorf("lacks %s", want)
		}
	}
}

func payments(count int) []*RowComponent {
	var rows []*RowComponent
	for index := range count {
		rows = append(rows, Row(element.Text("Payment "+strconv.Itoa(index+1))))
	}
	return rows
}

func TestFirstPageIsAListInAFocusableRegion(t *testing.T) {
	html := Root("/payments/rows", payments(3)...).Total(12000).RowHeight(40).PageSize(25).Label("Payments").Element().RenderIn(i18n.English)
	assertHas(t, html,
		`role="region"`, `tabindex="0"`, `aria-label="Payments"`, `x-bind="viewport"`,
		`<ul`, `role="list"`, `x-bind="list"`, `<li`, "Payment 3",
		`aria-posinset="3"`, `aria-setsize="12000"`,
		`gomixVirtualList({&#34;address&#34;:&#34;/payments/rows&#34;,&#34;rowHeight&#34;:40,&#34;pageSize&#34;:25,&#34;total&#34;:12000})`,
		`role="status"`, `data-message-rows-loaded=`, `data-message-loading-more=`,
	)
	if strings.Count(html, "aria-posinset=") != 3 {
		t.Error("a row was placed twice")
	}
}

func TestAnUnknownTotalIsMinusOne(t *testing.T) {
	html := Root("/payments/rows", payments(1)...).Element().Render()
	assertHas(t, html, `aria-setsize="-1"`, `&#34;total&#34;:-1`)
}

func TestNextLinksToTheNextPageWithoutJavaScript(t *testing.T) {
	html := Root("/payments/rows", payments(1)...).Next("/payments?offset=50").Element().RenderIn(i18n.English)
	assertHas(t, html, `href="/payments?offset=50"`, `x-bind="more"`, "Load more")
}

func TestReadWindowKeepsTheLimitInBounds(t *testing.T) {
	for query, want := range map[string]Window{
		"":                      {Offset: 0, Limit: 50},
		"?offset=100&limit=20":  {Offset: 100, Limit: 20},
		"?offset=-4&limit=9000": {Offset: 0, Limit: 500},
		"?offset=x&limit=y":     {Offset: 0, Limit: 50},
	} {
		if got := ReadWindow(httptest.NewRequest("GET", "/rows"+query, nil), 50); got != want {
			t.Errorf("%q: %+v, want %+v", query, got, want)
		}
	}
}

func TestRowsAnswerNumbersFromTheOffset(t *testing.T) {
	html := components.Render(Rows(Window{Offset: 50, Limit: 2}, 12000, payments(2)...))
	assertHas(t, html, `aria-posinset="51"`, `aria-posinset="52"`, `aria-setsize="12000"`, `data-part="row"`)
	if strings.Contains(html, "<fragment") {
		t.Error("the fragment wrapper was rendered")
	}
}

func TestScriptDefinesTheBehaviour(t *testing.T) {
	if err := behavior.CheckScript(scripts, virtualListData, viewportBinding, listBinding, moreBinding); err != nil {
		t.Error(err)
	}
	var said []behavior.ScriptMessage
	for _, message := range virtualListMessages {
		said = append(said, message.message)
	}
	if err := behavior.CheckMessages(scripts, virtualListData, said...); err != nil {
		t.Error(err)
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	css := strings.Join(recipe.CSS(theme.Default), "\n")
	assertHas(t, css, ".gomix-virtual-list__viewport", ".gomix-virtual-list__row")
}
