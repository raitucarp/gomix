package native_checkbox

import (
	"github.com/raitucarp/gomix/components/ui"
	"strings"
	"testing"
)

func TestRendersTheNativeControl(t *testing.T) {
	html := Root().Name("choice").Value("yes").Checked().Disabled().Required().Element().Render()
	for _, want := range []string{"<input", `type="checkbox"`, `name="choice"`, `value="yes"`, "checked", "disabled", "required", `data-scope="native-checkbox"`} {
		if !strings.Contains(html, want) {
			t.Errorf("checkbox lacks %s:\n%s", want, html)
		}
	}
}

func TestPaletteTintsTheControl(t *testing.T) {
	if html := Root().Palette(ui.PaletteGreen).Element().Render(); !strings.Contains(html, `data-palette="green"`) {
		t.Errorf("no palette:\n%s", html)
	}
}
