package kanban

import (
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/i18n"
	"github.com/raitucarp/gomix/theme"
)

func board() *RootComponent {
	return Root(
		Column("todo", "To do",
			Card("42", "Fix the login page", element.Text("Reported twice")),
			Card("43", "Write the release notes"),
		),
		Column("done", "Done"),
	)
}

func assertHas(t *testing.T, html string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(html, want) {
			t.Errorf("lacks %s", want)
		}
	}
}

func TestCardsAreFocusableDraggableAndDescribed(t *testing.T) {
	html := board().Label("Sprint").Element().RenderIn(i18n.English)
	assertHas(t, html,
		`role="region"`, `aria-label="Sprint"`, `x-data="gomixKanban({})"`,
		`id="gomix-kanban-instructions"`, "Press Space or Enter to pick up a card",
		`role="status"`, `aria-live="polite"`,
		`<section`, `aria-labelledby="gomix-kanban-column-todo"`, `<h3`, `id="gomix-kanban-column-todo"`,
		`<ul`, `x-bind="list"`, `<li`, `data-card="42"`, `tabindex="0"`, `draggable="true"`,
		`aria-describedby="gomix-kanban-instructions"`, `x-bind="card"`, "Reported twice",
		`data-column="done"`,
	)
	if strings.Contains(html, "<form") {
		t.Error("a board without an address has forms")
	}
}

func TestMessagesAreWrittenForTheScript(t *testing.T) {
	html := board().Element().RenderIn(i18n.English)
	assertHas(t, html, `data-message-card-picked-up=`, `data-message-card-moved=`, `data-message-move-cancelled=`)
}

func TestSaveToWritesTheSaveFormAndAFormPerCard(t *testing.T) {
	html := board().SaveTo("/board/moves").Id("sprint").Element().RenderIn(i18n.English)
	assertHas(t, html,
		`id="sprint"`, `aria-describedby="sprint-instructions"`,
		`data-part="save"`, `hidden`, `hx-post="/board/moves"`, `hx-swap="none"`,
		`action="/board/moves"`, `method="post"`, `name="card" value="42"`, `name="position" value="-1"`,
		`x-bind="moveForm"`, `<select`, `name="column"`, "Move Fix the login page",
	)
	if count := strings.Count(html, `data-part="save"`); count != 1 {
		t.Errorf("%d save forms, want one", count)
	}
	if count := strings.Count(html, `x-bind="moveForm"`); count != 2 {
		t.Errorf("%d move forms, want two", count)
	}
}

func TestReadMoveReadsThePostedMove(t *testing.T) {
	request := httptest.NewRequest("POST", "/board/moves", strings.NewReader(url.Values{
		"card": {"42"}, "column": {"done"}, "position": {"1"},
	}.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	move, ok := ReadMove(request)
	if !ok || move != (Move{Card: "42", Column: "done", Position: 1}) {
		t.Errorf("read %+v, %v", move, ok)
	}

	request = httptest.NewRequest("POST", "/board/moves", strings.NewReader("card=42&column=done&position=-1"))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if move, _ := ReadMove(request); move.Position != AtTheEnd {
		t.Errorf("position %d, want the end", move.Position)
	}

	request = httptest.NewRequest("POST", "/board/moves", strings.NewReader("card=42"))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if _, ok := ReadMove(request); ok {
		t.Error("a move without a column was read")
	}
}

func TestScriptDefinesTheBehaviour(t *testing.T) {
	if err := behavior.CheckScript(scripts, kanbanData, cardBinding, listBinding, moveFormBinding); err != nil {
		t.Error(err)
	}
	var said []behavior.ScriptMessage
	for _, message := range kanbanMessages {
		said = append(said, message.message)
	}
	if err := behavior.CheckMessages(scripts, kanbanData, said...); err != nil {
		t.Error(err)
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	css := strings.Join(recipe.CSS(theme.Default), "\n")
	assertHas(t, css, ".gomix-kanban__card", "[data-grabbed]", ".gomix-kanban__list")
}
