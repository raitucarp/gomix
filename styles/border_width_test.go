package styles

import (
	"testing"

	"github.com/raitucarp/gomix/value"
)

func TestWidthsKeepTheirOwnUnit(t *testing.T) {
	for _, test := range []struct {
		apply    ApplyProp
		property string
		want     string
	}{
		{Border(), "border-width", "1px"},
		{Border(value.Number(0)), "border-width", "0px"},
		{Border(value.Number(2)), "border-width", "2px"},
		{Outline(value.Number(2)), "outline-width", "2px"},
		{BorderX(value.Number(4)), "border-inline-width", "4px"},
		{Border(value.Px(2)), "border-width", "2px"},
		{Outline(value.Rem(400)), "outline-width", "400rem"},
		{BorderB(value.Px(3.5)), "border-bottom-width", "3.5px"},
	} {
		if got := declarationOf(t, test.apply, test.property); got != test.want {
			t.Errorf("%s = %q, want %q", test.property, got, test.want)
		}
	}
}

// TestDividersSwapSidesWhenReversed checks that DivideX and DivideY read
// the reverse flag their Reverse utilities set on the children, as in
// Tailwind CSS, and take a plain number as pixels.
func TestDividersSwapSidesWhenReversed(t *testing.T) {
	for _, c := range []struct {
		name string
		prop ApplyProp
		want string
	}{
		{"DivideX()", DivideX(),
			":where(.c > :not(:last-child)){border-inline-end-width:calc(1px * calc(1 - var(--divide-x-reverse, 0)));border-inline-start-width:calc(1px * var(--divide-x-reverse, 0))}"},
		{"DivideY(Number(2))", DivideY(value.Number(2)),
			":where(.c > :not(:last-child)){border-bottom-width:calc(2px * calc(1 - var(--divide-y-reverse, 0)));border-top-width:calc(2px * var(--divide-y-reverse, 0))}"},
		{"DivideXReverse()", DivideXReverse(), ":where(.c > :not(:last-child)){--divide-x-reverse:1}"},
		{"DivideYReverse()", DivideYReverse(), ":where(.c > :not(:last-child)){--divide-y-reverse:1}"},
	} {
		if css := renderCSS(t, ".c", c.prop); css != c.want {
			t.Errorf("%s:\n got %s\nwant %s", c.name, css, c.want)
		}
	}
}
