package value

import "testing"

func TestLightDarkColor(t *testing.T) {
	actual := LightDarkColor(Hex("#FFFFFF"), Property("color-gray-dark-50")).Value()
	if expected := "light-dark(#FFFFFF, var(--color-gray-dark-50))"; actual != expected {
		t.Errorf("actual %s is not equal %s", actual, expected)
	}
}

func TestRadialGradient(t *testing.T) {
	t.Run("stops alone", func(t *testing.T) {
		actual := RadialGradient(Hex("#000000"), Transparent()).Value()
		if expected := "radial-gradient(#000000, transparent)"; actual != expected {
			t.Errorf("actual %s is not equal %s", actual, expected)
		}
	})
	t.Run("size, centre and stops", func(t *testing.T) {
		actual := RadialGradient(ColorStop(Property("glow"), Percent(0)), ColorStop(Transparent(), Percent(70))).
			Size(Percent(60), Percent(50)).
			At(Percent(0), Percent(0)).
			Value()
		if expected := "radial-gradient(60% 50% at 0% 0%, var(--glow) 0%, transparent 70%)"; actual != expected {
			t.Errorf("actual %s is not equal %s", actual, expected)
		}
	})
}

func TestLayers(t *testing.T) {
	actual := Layers(RadialGradient(Transparent()), Url("a.png")).Value()
	if expected := "radial-gradient(transparent), url(a.png)"; actual != expected {
		t.Errorf("actual %s is not equal %s", actual, expected)
	}
}
