package design

import (
	"math"
	"testing"
)

// Every form of colour the package reads gives the same colour.
func TestParseColor(t *testing.T) {
	for _, text := range []string{"#0090ff", "#0090FF", "rgb(0 144 255)", "rgba(0, 144, 255, 1)", "rgb(0% 56.47% 100%)"} {
		color, err := parseColor(text)
		if err != nil {
			t.Errorf("%s: %v", text, err)
			continue
		}
		if color.hex() != "#0090ff" {
			t.Errorf("%s read as %s", text, color.hex())
		}
	}
	if color, _ := parseColor("#09f8"); color.hex() != "#0099ff88" {
		t.Errorf("short hex with alpha: %s", color.hex())
	}
	for _, text := range []string{"", "#12", "blue", "rgb(1 2)", "hsl(0 0% 0%)"} {
		if _, err := parseColor(text); err == nil {
			t.Errorf("%q should not read as a colour", text)
		}
	}
}

// Converting to OKLCH and back gives the colour again, and OKLCH matches
// published values.
func TestOklchRoundTrip(t *testing.T) {
	for _, text := range []string{"#0090ff", "#e54d2e", "#ffe629", "#202020", "#ffffff"} {
		color := mustParse(text)
		if back := color.toOklch().toRgb().hex(); back != text {
			t.Errorf("%s came back as %s", text, back)
		}
	}
	white := mustParse("#ffffff").toOklch()
	if math.Abs(white.lightness-1) > 0.001 || white.chroma > 0.001 {
		t.Errorf("white: %+v", white)
	}
	if color, _ := parseColor("oklch(0.628 0.2577 29.23)"); color.hex() != "#ff0000" {
		t.Errorf("oklch red read as %s", color.hex())
	}
}

// A colour outside sRGB loses chroma until it fits, and keeps its hue.
func TestDisplayable(t *testing.T) {
	vivid := oklch{lightness: 0.7, chroma: 0.4, hue: 150}
	if vivid.toRgb().inGamut() {
		t.Fatal("the test colour should be outside sRGB")
	}
	fitted := vivid.displayable()
	if !fitted.inGamut() {
		t.Fatalf("not fitted: %+v", fitted)
	}
	if hue := fitted.toOklch().hue; math.Abs(hue-150) > 1 {
		t.Errorf("hue moved to %.1f", hue)
	}
}

// Contrast follows WCAG: black on white is 21 to 1.
func TestContrast(t *testing.T) {
	if ratio := contrast(mustParse("#000"), mustParse("#fff")); math.Abs(ratio-21) > 0.01 {
		t.Errorf("black on white: %.2f", ratio)
	}
}
