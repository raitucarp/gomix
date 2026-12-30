package styles

import (
	"testing"

	"github.com/raitucarp/gomix/value"
)

func TestLonghandsComeAfterTheirShorthand(t *testing.T) {
	cases := []struct {
		name  string
		props []ApplyProp
		order []string
	}{
		{"padding", []ApplyProp{Px(2), P(4)}, []string{"padding:", "padding-inline:"}},
		{"padding sides", []ApplyProp{Ps(1), Px(2), P(4)}, []string{"padding:", "padding-inline:", "padding-inline-start:"}},
		{"margin", []ApplyProp{Mt(2), M(4)}, []string{"margin:", "margin-top:"}},
		{"gap", []ApplyProp{GapX(2), Gap(4)}, []string{"gap:", "column-gap:"}},
		{"inset", []ApplyProp{Top(2), Inset(4)}, []string{"inset:", "top:"}},
		{"border width", []ApplyProp{BorderT(value.Px(2)), Border(value.Px(4))}, []string{"border-width:", "border-top-width:"}},
		{"place items", []ApplyProp{ItemsCenter(), PlaceItemsStart()}, []string{"place-items:", "align-items:"}},
	}
	for _, c := range cases {
		css := renderCSS(t, ".c", c.props...)
		t.Run(c.name, func(t *testing.T) { assertOrder(t, css, c.order...) })
	}
}

func TestDeclarationsSplitOutsideParenthesesAndQuotes(t *testing.T) {
	got := splitDeclarations(`background-image:url("data:image/svg+xml;utf8,<svg/>");content:";";color:red;`)
	want := []string{`background-image:url("data:image/svg+xml;utf8,<svg/>")`, `content:";"`, "color:red"}
	if len(got) != len(want) {
		t.Fatalf("got %q, want %q", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("declaration %d = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestShorthandDepth(t *testing.T) {
	for property, want := range map[string]int{
		"padding": 0, "padding-inline": 1, "padding-inline-start": 2,
		"border": 0, "border-width": 1, "border-top-width": 2, "border-inline-start-width": 3,
		"color": 0, "--ring-shadow": 0,
	} {
		if got := shorthandDepth[property]; got != want {
			t.Errorf("depth of %s = %d, want %d", property, got, want)
		}
	}
}
