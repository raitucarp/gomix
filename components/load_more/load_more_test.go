package load_more

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/raitucarp/gomix/theme"
)

func assertHas(t *testing.T, html string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(html, want) {
			t.Errorf("lacks %s:\n%s", want, html)
		}
	}
}

func TestLoadMoreIsAPlainLinkThatHtmxFetchesInPlace(t *testing.T) {
	html := Root("/posts?page=2").Element().Render()
	assertHas(t, html,
		`<a href="/posts?page=2"`, `data-part="trigger"`, "Load more",
		`hx-get="/posts?page=2"`, `hx-target="closest .gomix-load-more"`, `hx-swap="outerHTML"`, `hx-trigger="click"`, `hx-indicator="this"`,
		`role="status"`, `aria-live="polite"`,
	)
}

func TestInfiniteLoadsWhenRevealedAndKeepsTheLink(t *testing.T) {
	html := Root("/posts?page=2").Infinite().Element().Render()
	assertHas(t, html, `hx-trigger="click, revealed"`, `data-infinite="true"`, `<a href="/posts?page=2"`)
	if strings.Count(html, "hx-trigger=") != 1 {
		t.Errorf("trigger written twice:\n%s", html)
	}
}

func TestLoadedAnnouncesTheCountAndListItemFitsAList(t *testing.T) {
	html := Root("/posts?page=3").Loaded(20).ListItem().Label("More posts").Element().Render()
	assertHas(t, html, "<li", "20 rows loaded", "More posts")
	if strings.Contains(html, "Load more") {
		t.Errorf("label not replaced:\n%s", html)
	}
}

func TestEndSaysNothingIsLeft(t *testing.T) {
	assertHas(t, End().ListItem().Element().Render(), "<li", `role="status"`, "Nothing more to load", `data-part="end"`)
}

func TestRequestedRecognisesHtmx(t *testing.T) {
	request := httptest.NewRequest("GET", "/posts?page=2", nil)
	if Requested(request) {
		t.Error("a plain request counts as htmx")
	}
	request.Header.Set(requestHeader, "true")
	if !Requested(request) {
		t.Error("an htmx request does not count")
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	css := strings.Join(recipe.CSS(theme.Default), "\n")
	assertHas(t, css, ".gomix-load-more__trigger", ".htmx-request")
}
