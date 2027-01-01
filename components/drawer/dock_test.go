package drawer

import (
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
	"strings"
	"testing"
)

// A docked drawer opens as a popover, from triggers inside it and outside
// it, and keeps its backdrop, with no modal window left behind.
func TestDockedDrawerIsAPopover(t *testing.T) {
	menu := filters().DockLg()
	outside := Trigger(element.Text("Menu")).Opens(menu).Element().Render()
	html := menu.Element().Render()
	for _, want := range []string{
		`data-dock="lg"`, `popover=""`, `id="filters"`, "data-backdrop",
		`commandfor="filters" command="toggle-popover"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s in\n%s", want, html)
		}
	}
	for _, unwanted := range []string{"<dialog", "closedby", "gomixModal", "aria-labelledby", `command="show-modal"`, `command="close"`} {
		if strings.Contains(html, unwanted) {
			t.Errorf("a docked drawer has %s:\n%s", unwanted, html)
		}
	}
	if strings.Count(html, `command="hide-popover"`) != 3 {
		t.Errorf("close and action triggers must hide the popover:\n%s", html)
	}
	for _, want := range []string{`commandfor="filters" command="toggle-popover"`, `aria-controls="filters"`, `data-dock="lg"`} {
		if !strings.Contains(outside, want) {
			t.Errorf("the outside trigger misses %s:\n%s", want, outside)
		}
	}
}

// From its breakpoint up, a docked drawer's boxes give way to its body
// and the parts of a drawer that opens hide.
func TestDockedDrawerLaysOutInThePage(t *testing.T) {
	css := strings.Join(recipe.CSS(theme.Default), "\n")
	for _, want := range []string{"@media (width >= 64rem)", `[data-dock="lg"]`, "display:contents", "display:none"} {
		if !strings.Contains(strings.ReplaceAll(css, ": ", ":"), want) {
			t.Errorf("the recipe misses %s", want)
		}
	}
}

// An outside trigger of a drawer that is not docked opens its window.
func TestOutsideTriggerOpensTheWindow(t *testing.T) {
	outside := Trigger(element.Text("Filters")).Opens(filters()).Element().Render()
	if !strings.Contains(outside, `commandfor="filters" command="show-modal"`) || strings.Contains(outside, "data-dock") {
		t.Errorf("wrong outside trigger:\n%s", outside)
	}
}
