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
