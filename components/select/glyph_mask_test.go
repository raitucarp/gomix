package selectbox

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/components/ui"
	lu "github.com/raitucarp/gomix/icons/lucide"
)

// A glyph the app replaces after the package loads still reaches the
// native picker: the checkmark draws the replacement, and drawing the
// original again restores it.
func TestCheckmarkFollowsReplaceGlyph(t *testing.T) {
	original := glyphImage(ui.GlyphCheck)
	ui.ReplaceGlyph(ui.GlyphCheck, lu.LuX)
	defer ui.ReplaceGlyph(ui.GlyphCheck, lu.LuCheck)

	replaced := glyphImage(ui.GlyphCheck)
	if replaced == original {
		t.Fatal("ReplaceGlyph did not change the check glyph's image")
	}
	rule := pseudoElementRule(t, "::checkmark")
	if !strings.Contains(rule, strings.ToLower(replaced)) {
		t.Errorf("::checkmark does not draw the replaced glyph: %s", rule)
	}
	if strings.Contains(rule, strings.ToLower(original)) {
		t.Errorf("::checkmark still draws the original glyph: %s", rule)
	}
}
