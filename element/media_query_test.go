package element

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/value"
)

func TestMediaQueryWritesItsConditions(t *testing.T) {
	cases := []struct {
		query MediaQuery
		want  string
	}{
		{Media(), "all"},
		{Media().Print(), "print"},
		{Media().MinimumWidth(value.Rem(48)), "(width >= 48rem)"},
		{Media().Screen().MinimumWidth(value.Rem(48)).PrefersDark(), "screen and (width >= 48rem) and (prefers-color-scheme: dark)"},
		{Media().MaximumWidth(value.Px(600)).Portrait(), "(width <= 600px) and (orientation: portrait)"},
		{Media().MinimumResolution(1.5), "(resolution >= 1.5dppx)"},
		{Media().PrefersReducedMotion(), "(prefers-reduced-motion: reduce)"},
		{Media().CanHover().FinePointer(), "(hover: hover) and (pointer: fine)"},
		{Media().ForcedColors().Or(Media().PrefersMoreContrast()), "(forced-colors: active), (prefers-contrast: more)"},
		{Media().CanHover().Not(), "not (hover: hover)"},
		{Media().CanHover().FinePointer().Not(), "not ((hover: hover) and (pointer: fine))"},
		{Media().Screen().Landscape().Not(), "not screen and (orientation: landscape)"},
		{Media().Not(), "not all"},
	}
	for _, each := range cases {
		if got := each.query.String(); got != each.want {
			t.Errorf("got %q, want %q", got, each.want)
		}
	}
}

// Chaining from one query twice gives two queries, neither of which holds
// the other's condition.
func TestMediaQueryChainsLeaveTheirStartAlone(t *testing.T) {
	wide := Media().MinimumWidth(value.Rem(48))
	dark := wide.PrefersDark()
	light := wide.PrefersLight()
	if wide.String() != "(width >= 48rem)" {
		t.Errorf("start changed to %q", wide.String())
	}
	if dark.String() != "(width >= 48rem) and (prefers-color-scheme: dark)" || light.String() != "(width >= 48rem) and (prefers-color-scheme: light)" {
		t.Errorf("chains share conditions: %q, %q", dark.String(), light.String())
	}
}

func TestMediaAttributesTakeAQuery(t *testing.T) {
	dark := Media().PrefersDark()
	for _, rendered := range []string{
		Link().Media(dark).Render(),
		Meta().Media(dark).Render(),
		Source().Media(dark).Render(),
		Style("").Media(dark).Render(),
	} {
		if !strings.Contains(rendered, `media="(prefers-color-scheme: dark)"`) {
			t.Errorf("no media query in %s", rendered)
		}
	}
}
