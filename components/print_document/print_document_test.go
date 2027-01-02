package print_document

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
)

func invoice() *RootComponent {
	return Root(
		ScreenOnly(element.Button(element.Text("Print"))),
		KeepTogether(element.H2(element.Text("Invoice")), element.P(element.Text("Due in thirty days."))),
		PageBreak(),
		PrintOnly(element.Text("Printed from example.com")),
	)
}

func TestDocumentPrintsWithNormalMarginsUprightWithLinkAddresses(t *testing.T) {
	html := invoice().Element().Render()
	for _, want := range []string{
		`class="gomix-print-document"`, `data-margin="normal"`, `data-orientation="portrait"`, `data-link-addresses="true"`,
		`data-part="screen-only"`, `data-part="print-only"`, `data-part="page-break"`, `data-part="keep-together"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("document lacks %s:\n%s", want, html)
		}
	}
}

func TestOptionsAndShortcutsSetTheSameAttributes(t *testing.T) {
	long := invoice().Margin(MarginNarrow).Orientation(Landscape).HideLinkAddresses().Element().Render()
	short := invoice().MarginNarrow().OrientationLandscape().HideLinkAddresses().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
	for _, want := range []string{`data-margin="narrow"`, `data-orientation="landscape"`, `data-link-addresses="false"`} {
		if !strings.Contains(short, want) {
			t.Errorf("document lacks %s:\n%s", want, short)
		}
	}
}

// Every margin and orientation the document offers has its named page.
func TestEveryMarginAndOrientationHasANamedPage(t *testing.T) {
	for _, margin := range []Margin{MarginNone, MarginNarrow, MarginNormal, MarginWide} {
		for _, orientation := range []Orientation{Portrait, Landscape} {
			name := "gomix-print-" + string(margin) + "-" + string(orientation)
			if !strings.Contains(stylesheet, "@page "+name+" {") || !strings.Contains(stylesheet, "page: "+name+";") {
				t.Errorf("stylesheet lacks the named page %s", name)
			}
		}
	}
}

func TestPrintRulesHideNavigationShowAddressesAndKeepFiguresWhole(t *testing.T) {
	for _, want := range []string{
		"@media print",
		`[role="navigation"]`,
		"display: none !important",
		`content: " (" attr(href) ")"`,
		"break-inside: avoid",
		"break-after: avoid",
	} {
		if !strings.Contains(stylesheet, want) {
			t.Errorf("stylesheet lacks %s", want)
		}
	}
	css := strings.Join(recipe.CSS(theme.Default), "\n")
	for _, want := range []string{"@media print", "break-before:page", "display:none"} {
		if !strings.Contains(css, want) {
			t.Errorf("recipe lacks %s:\n%s", want, css)
		}
	}
}
