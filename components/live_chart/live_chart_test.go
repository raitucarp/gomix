package live_chart

import (
	"io/fs"
	"strings"
	"testing"
	"time"

	"github.com/raitucarp/gomix"
	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/i18n"
	"github.com/raitucarp/gomix/theme"
)

// salesChanged is the event a stream of sales charts sends.
const salesChanged gomix.ServerEvent = "sales-changed"

func chart() *element.HtmlElement {
	figure := element.Figure(element.Text("chart")).Element()
	figure.AddAttributeBool("data-chart")
	return figure
}

func assertHas(t *testing.T, html string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(html, want) {
			t.Errorf("lacks %s", want)
		}
	}
}

func TestPollAsksTheRouteForTheChart(t *testing.T) {
	html := Root(chart()).Poll("/sales/chart", 10*time.Second).Label("Sales today").Element().RenderIn(i18n.English)
	assertHas(t, html,
		`role="region"`, `aria-label="Sales today"`, "data-chart",
		`hx-get="/sales/chart"`, `hx-trigger="every 10s"`, `hx-swap="innerHTML"`,
		`data-part="pause"`, `aria-pressed="false"`, "hidden", "Pause live updates", `type="button"`,
	)
}

func TestStreamSwapsTheChartEachEventSends(t *testing.T) {
	html := Root(chart()).Stream("/sales/stream", salesChanged).Element().Render()
	assertHas(t, html, `sse-connect="/sales/stream"`, `hx-ext="sse"`, `sse-swap="sales-changed"`, `hx-swap="innerHTML"`)
	if strings.Contains(html, "hx-get") {
		t.Error("a streamed chart also polls")
	}
}

func TestScriptHoldsUpdatesWhilePaused(t *testing.T) {
	source, err := fs.ReadFile(scripts, "scripts/gomixLiveChart.js")
	if err != nil {
		t.Fatal(err)
	}
	assertHas(t, string(source), "htmx:beforeRequest", "htmx:sseBeforeMessage", "aria-pressed", `data-part="pause"`, "data-paused")
	bundle, err := behavior.Script()
	if err != nil || !strings.Contains(bundle, "htmx:sseBeforeMessage") {
		t.Errorf("bundle lacks the live chart script: %v", err)
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	css := strings.Join(recipe.CSS(theme.Default), "\n")
	assertHas(t, css, ".gomix-live-chart__frame", "[data-paused]")
}
