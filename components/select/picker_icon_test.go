package selectbox

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/theme"
	"strings"
	"testing"
)

// The native select draws the scripted picker's chevron, not the browser's
// triangle.
func TestPickerIconDrawsTheChevron(t *testing.T) {
	rule := pseudoElementRule(t, "::picker-icon")
	drawsAGlyph(t, rule)
	if !strings.Contains(rule, strings.ToLower(glyphImage(ui.GlyphChevronDown))) {
		t.Errorf("::picker-icon does not draw the chevron glyph: %s", rule)
	}
}

// While the picker is open, the chevron turns over, as the scripted
// picker's does.
func TestOpenPickerTurnsTheChevronOver(t *testing.T) {
	for _, rule := range recipe.CSS(theme.Default) {
		if strings.Contains(rule, ":open)::picker-icon{") && strings.Contains(rule, "--scale-y:calc(100% * -1)") {
			return
		}
	}
	t.Error("no rule turns ::picker-icon over while the select is open")
}
