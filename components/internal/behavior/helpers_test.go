package behavior

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/element"
)

func assertAttributes(t *testing.T, el *element.HtmlElement, want map[string]string) {
	t.Helper()
	for attr, value := range want {
		if got := el.GetAttribute(attr); got != value {
			t.Errorf("%s = %q, want %q", attr, got, value)
		}
	}
}

func TestRovingFocus(t *testing.T) {
	group := element.Div().Element()
	RovingFocus(group, RovingOptions{Orientation: Horizontal, NoLoop: true})

	assertAttributes(t, group, map[string]string{
		"x-data":            `gomixRovingFocus({"orientation":"horizontal","loop":false,"typeahead":true})`,
		"x-bind":            "group",
		"data-roving-group": "",
	})
}

func TestCollection(t *testing.T) {
	single, multiple := element.Div().Element(), element.Div().Element()
	Collection(single, CollectionOptions{Value: []string{"a"}})
	Collection(multiple, CollectionOptions{Multiple: true, Value: []string{"a", "b"}})

	assertAttributes(t, single, map[string]string{"x-data": `gomixCollection({"value":"a"})`})
	assertAttributes(t, multiple, map[string]string{"x-data": `gomixCollection({"multiple":true,"value":["a","b"]})`})

	item := element.Button().Element()
	CollectionItem(item, `it's "quoted"`)
	assertAttributes(t, item, map[string]string{"data-value": `it's "quoted"`, "x-bind": "item"})
}

func TestPresenceRendersClosedStateOnServer(t *testing.T) {
	el := element.Div().Element()
	Presence(el, "open", false)

	assertAttributes(t, el, map[string]string{
		"x-show":            "open",
		"x-bind:data-state": "$gomixState(open)",
		"data-state":        "closed",
	})
	for _, attr := range []string{"x-transition", "x-cloak"} {
		if !strings.Contains(el.Render(), attr) {
			t.Errorf("closed presence lacks %s: %s", attr, el.Render())
		}
	}
}

func TestDismissable(t *testing.T) {
	el := element.Div().Element()
	Dismissable(el, "open = false")
	assertAttributes(t, el, map[string]string{
		"@click.outside":               "open = false",
		"@keydown.escape.prevent.stop": "open = false",
	})
}

func TestAnchor(t *testing.T) {
	trigger, content := element.Button().Element(), element.Div().Element()
	Anchor(trigger, content, "menu-1", BottomStart)

	assertAttributes(t, trigger, map[string]string{
		"id":                 "menu-1",
		"data-style-default": "anchor-name:--gomix-anchor-menu-1",
	})
	assertAttributes(t, content, map[string]string{
		"data-placement": "bottom-start",
		"x-init":         `$gomixAnchor("bottom-start", "menu-1")`,
	})
	style := content.GetData("style-default")
	for _, want := range []string{"position:absolute", "position-anchor:--gomix-anchor-menu-1", "position-area:bottom span-right", "position-try-fallbacks:flip-block, flip-inline"} {
		if !strings.Contains(style, want) {
			t.Errorf("content style %q lacks %q", style, want)
		}
	}
}

func TestAnchorUnknownPlacementFallsBackToBottom(t *testing.T) {
	content := element.Div().Element()
	Anchor(element.Button().Element(), content, "a", "sideways")
	assertAttributes(t, content, map[string]string{"data-placement": "bottom"})
}
