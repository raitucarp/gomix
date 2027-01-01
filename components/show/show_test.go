package show

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func TestServerConditionRendersOneBranchWithoutAWrapper(t *testing.T) {
	shown := element.Div(Root(true, element.Text("Admin tools")).Fallback(element.Text("Read only"))).Element().Render()
	if !strings.Contains(shown, "Admin tools") || strings.Contains(shown, "Read only") {
		t.Errorf("expected only the content:\n%s", shown)
	}
	hidden := element.Div(Root(false, element.Text("Admin tools")).Fallback(element.Text("Read only"))).Element().Render()
	if strings.Contains(hidden, "Admin tools") || !strings.Contains(hidden, "Read only") {
		t.Errorf("expected only the fallback:\n%s", hidden)
	}
	if strings.Contains(shown, "gomix-show") {
		t.Errorf("a server condition needs no wrapper:\n%s", shown)
	}
	if empty := element.Div(Root(false, element.Text("Admin tools"))).Element().Render(); strings.Contains(empty, "Admin") {
		t.Errorf("no fallback should render nothing:\n%s", empty)
	}
}

func TestBoundStateRendersBothBranches(t *testing.T) {
	html := Root(false, element.Text("Details")).Fallback(element.Text("Summary")).Bind("expanded").Element().Render()
	for _, want := range []string{`x-show="expanded"`, `x-bind:data-state="$gomixState(expanded)"`, `data-state="closed"`, "x-cloak",
		`data-part="content"`, `data-part="fallback"`, "Details", "Summary"} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s:\n%s", want, html)
		}
	}
	open := Root(true, element.Text("Details")).Bind("expanded").Element().Render()
	if !strings.Contains(open, `data-state="open"`) || strings.Contains(open, "x-cloak") {
		t.Errorf("an initially true state shows the content at once:\n%s", open)
	}
}

func TestFallbackHidesWhileOpen(t *testing.T) {
	all := strings.Join(recipe.CSS(theme.Default), "\n")
	for _, want := range []string{"display:contents", `.gomix-show__fallback:is([data-state="open"] > *)`} {
		if !strings.Contains(all, want) {
			t.Errorf("recipe CSS lacks %s:\n%s", want, all)
		}
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	for _, rule := range recipe.CSS(theme.Default) {
		if strings.Contains(rule, ":;") || strings.Contains(rule, ":}") {
			t.Errorf("empty declaration in %q", rule)
		}
		lexer := css.NewParser(parse.NewInputString(rule), false)
		for {
			grammar, _, _ := lexer.Next()
			if grammar == css.ErrorGrammar {
				if err := lexer.Err(); err != nil && err.Error() != "EOF" {
					t.Errorf("invalid CSS %q: %v", rule, err)
				}
				break
			}
		}
	}
}

func TestScopeDeclaresTheStateAndToggleSwitchesIt(t *testing.T) {
	html := Scope("expanded", true,
		Toggle("expanded", element.Text("Expand")),
		Root(true, element.Text("Details")).Bind("expanded"),
	).Element().Render()
	for _, want := range []string{
		`x-data="{&#34;expanded&#34;:true}"`,
		`<div class="gomix-show__scope"`,
		`<label class="gomix-show__toggle"`,
		`<input type="checkbox" class="gomix-show__toggle-input" data-scope="show" data-part="toggle-input" x-model="expanded"/>`,
		"Expand</label>",
		`x-show="expanded"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s:\n%s", want, html)
		}
	}
}
