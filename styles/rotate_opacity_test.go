package styles

import (
	"testing"

	"github.com/raitucarp/gomix/value"
)

func declarationOf(t *testing.T, apply ApplyProp, property string) string {
	t.Helper()
	properties, isProperties := apply(&Style{}).(*Properties)
	if !isProperties {
		t.Fatalf("%s: not plain properties", property)
	}
	return (*properties)[property]
}

func TestRotateWritesDegreesLikeTailwind(t *testing.T) {
	for angle, want := range map[any]string{
		180:                    "180deg",
		-45:                    "calc(45deg * -1)",
		12.5:                   "12.5deg",
		float32(-2.5):          "calc(2.5deg * -1)",
		value.Literal("1turn"): "1turn",
	} {
		if got := declarationOf(t, Rotate(angle), "rotate"); got != want {
			t.Errorf("Rotate(%v) = %q, want %q", angle, got, want)
		}
	}
}

func TestOpacityAcceptsAnyValue(t *testing.T) {
	if got := declarationOf(t, Opacity(value.Number(0.5)), "opacity"); got != "0.5" {
		t.Errorf("Opacity(Number(0.5)) = %q", got)
	}
}
