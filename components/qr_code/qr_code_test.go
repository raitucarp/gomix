package qr_code

import (
	"bytes"
	"encoding/base64"
	"strings"
	"testing"

	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func TestReedSolomonMatchesTheStandardExample(t *testing.T) {
	data := []byte{16, 32, 12, 86, 97, 128, 236, 17, 236, 17, 236, 17, 236, 17, 236, 17}
	want := []byte{165, 36, 212, 193, 237, 54, 199, 135, 44, 85}
	if got := reedSolomonRemainder(data, reedSolomonDivisor(10)); !bytes.Equal(got, want) {
		t.Errorf("remainder = %v, want %v", got, want)
	}
}

func TestSmallestVersion(t *testing.T) {
	for _, test := range []struct {
		length  int
		level   ErrorCorrection
		version int
		fits    bool
	}{
		{0, ErrorCorrectionLow, 1, true},
		{17, ErrorCorrectionLow, 1, true},
		{18, ErrorCorrectionLow, 2, true},
		{14, ErrorCorrectionMedium, 1, true},
		{7, ErrorCorrectionHigh, 1, true},
		{8, ErrorCorrectionHigh, 2, true},
		{2953, ErrorCorrectionLow, 40, true},
		{2954, ErrorCorrectionLow, 0, false},
		{1273, ErrorCorrectionHigh, 40, true},
	} {
		version, fits := smallestVersion(test.length, test.level)
		if version != test.version || fits != test.fits {
			t.Errorf("%d bytes at %s: version %d, %v; want %d, %v", test.length, test.level, version, fits, test.version, test.fits)
		}
	}
}

func TestFunctionPatterns(t *testing.T) {
	grid, _ := encode([]byte("gomix"), ErrorCorrectionMedium, automaticMask)
	if grid.size != 21 {
		t.Fatalf("size = %d, want 21", grid.size)
	}
	for _, corner := range [][2]int{{0, 0}, {14, 0}, {0, 14}} {
		for y := range 7 {
			for x := range 7 {
				distance := max(abs(x-3), abs(y-3))
				if want := distance != 2; grid.dark[corner[1]+y][corner[0]+x] != want {
					t.Errorf("finder at %v is wrong at (%d, %d)", corner, x, y)
				}
			}
		}
	}
	for index := 8; index < 13; index++ {
		if grid.dark[6][index] != (index%2 == 0) || grid.dark[index][6] != (index%2 == 0) {
			t.Errorf("timing pattern is wrong at %d", index)
		}
	}
	if !grid.dark[grid.size-8][8] {
		t.Error("the dark module is light")
	}
}

func TestAlignmentPositions(t *testing.T) {
	for version, want := range map[int][]int{1: nil, 2: {6, 18}, 7: {6, 22, 38}, 32: {6, 34, 60, 86, 112, 138}, 40: {6, 30, 58, 86, 114, 142, 170}} {
		got := alignmentPositions(version)
		if len(got) != len(want) {
			t.Errorf("version %d: %v, want %v", version, got, want)
			continue
		}
		for index := range got {
			if got[index] != want[index] {
				t.Errorf("version %d: %v, want %v", version, got, want)
			}
		}
	}
}

func TestVersionInformation(t *testing.T) {
	grid := newMatrix(7)
	grid.drawVersion(7)
	// Version 7's information is 000111110010010100, least significant
	// bit first down the columns of the block above the lower left finder.
	bits := 0b000111110010010100
	for index := range 18 {
		if grid.dark[grid.size-11+index%3][index/3] != (bits>>index&1 == 1) {
			t.Fatalf("version information is wrong at bit %d", index)
		}
	}
}

func TestRootDrawsTheCode(t *testing.T) {
	code := Root("https://gomix.raitucarp.name")
	html := code.Element().Render()
	for _, want := range []string{`class="gomix-qr-code"`, "<svg", `role="img"`, `aria-label="QR code"`, `viewBox="0 0 37 37"`, `shape-rendering="crispEdges"`, `<path`, `data-part="pattern"`, `d="M4 4h7v1h-7z`, `data-error-correction="M"`} {
		if !strings.Contains(html, want) {
			t.Errorf("code lacks %s:\n%s", want, html)
		}
	}
	if len(code.Modules()) != 29 {
		t.Errorf("modules = %d rows, want 29", len(code.Modules()))
	}
}

func TestOptionsRedrawTheCode(t *testing.T) {
	code := Root("gomix").Margin(1).ErrorCorrection(ErrorCorrectionHigh).Label("The word gomix")
	html := code.Element().Render()
	for _, want := range []string{`viewBox="0 0 23 23"`, `d="M1 1h7v1h-7z`, `data-error-correction="H"`, `aria-label="The word gomix"`} {
		if !strings.Contains(html, want) {
			t.Errorf("code lacks %s:\n%s", want, html)
		}
	}
	if again := code.Element().Render(); again != html || strings.Count(again, "<path") != 1 {
		t.Errorf("rendering twice changed the code:\n%s", again)
	}
}

func TestTooLongTextLeavesTheCodeEmpty(t *testing.T) {
	code := Root(strings.Repeat("x", 3000))
	html := code.Element().Render()
	if !strings.Contains(html, "data-invalid") || strings.Contains(html, "<path") || code.Modules() != nil {
		t.Errorf("too long text was drawn:\n%s", html)
	}
	if button := DownloadButton(code, "code.svg").Element().Render(); !strings.Contains(button, `aria-disabled="true"`) {
		t.Errorf("download of an empty code is enabled:\n%s", button)
	}
}

func TestDownloadButtonLinksToAnImage(t *testing.T) {
	html := DownloadButton(Root("gomix"), "gomix.svg", element.Text("Download")).Element().Render()
	const prefix = `href="data:image/svg+xml;base64,`
	start := strings.Index(html, prefix)
	if start < 0 || !strings.Contains(html, `download="gomix.svg"`) || !strings.Contains(html, ">Download<") {
		t.Fatalf("download button:\n%s", html)
	}
	encoded := html[start+len(prefix):]
	encoded = encoded[:strings.IndexByte(encoded, '"')]
	file, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`xmlns="http://www.w3.org/2000/svg"`, `viewBox="0 0 29 29"`, `fill="#fff"`, "<path"} {
		if !strings.Contains(string(file), want) {
			t.Errorf("image lacks %s:\n%s", want, file)
		}
	}
}

func TestOverlayIsDecorative(t *testing.T) {
	html := Root("gomix").Overlay(element.Text("G")).Element().Render()
	if !strings.Contains(html, `data-part="overlay"`) || !strings.Contains(html, `aria-hidden="true"`) {
		t.Errorf("overlay:\n%s", html)
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := Root("gomix").Size(SizeLg).ErrorCorrection(ErrorCorrectionQuartile).Palette(ui.PaletteBlue).Element().Render()
	short := Root("gomix").SizeLarge().ErrorCorrectionQuartile().PaletteBlue().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
	for _, attribute := range []string{`data-size="lg"`, `data-error-correction="Q"`, `data-palette="blue"`, `data-fill="palette"`} {
		if !strings.Contains(short, attribute) {
			t.Errorf("missing %s", attribute)
		}
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	assertValidRecipe(t, recipe.CSS(theme.Default))
}

// assertValidRecipe fails the test if a rule does not parse as CSS or has a
// declaration without a value.
func assertValidRecipe(t *testing.T, rules []string) {
	t.Helper()
	for _, rule := range rules {
		lexer := css.NewParser(parse.NewInputString(rule), false)
		for {
			grammar, _, data := lexer.Next()
			if grammar == css.ErrorGrammar {
				if err := lexer.Err(); err != nil && err.Error() != "EOF" {
					t.Errorf("invalid CSS %q: %v", rule, err)
				}
				break
			}
			if grammar == css.DeclarationGrammar && len(lexer.Values()) == 0 {
				t.Errorf("empty declaration %s in %q", data, rule)
			}
		}
	}
}
