package hyperscript

import (
	"runtime"
	"strings"
	"testing"

	"github.com/raitucarp/gomix/element"
)

// An interpolation fills with its expression whenever its template is
// written, after any number of other interpolations, and text that only
// looks like one is left as it is.
func TestInterpolationsFillWithTheirExpression(t *testing.T) {
	early := interpolation(`${x > max and "a&b" or 'x'}`)
	for range 10000 {
		interpolation("${other}")
	}
	late := interpolation("${unescaped item}")
	looksLikeOne := "gomixInterpolation gomixInterpolationzzx gomixInterpolationx"
	rendered := element.P(element.Text(early + " " + looksLikeOne)).Element().Title(late).Render()
	want := `<p title="${unescaped item}">${x > max and "a&b" or 'x'} ` + looksLikeOne + `</p>`
	if filled := fillInterpolations(rendered); filled != want {
		t.Errorf("filled %s\nwant   %s", filled, want)
	}
}

// A generated name's number holds no letter that ends an interpolation's
// name, so the expression and the name read back whole.
func TestGeneratedNumbersHoldNoInterpolationEnd(t *testing.T) {
	number := strings.TrimPrefix(GeneratedName(""), "gomix")
	if strings.Contains(number, interpolationEnd) {
		t.Errorf("a generated name's number %s holds %q", number, interpolationEnd)
	}
}

// Templates that read new expressions on every page keep nothing for
// them, however many pages render.
func TestInterpolationsKeepNothing(t *testing.T) {
	heapInUse := func() uint64 {
		runtime.GC()
		var statistics runtime.MemStats
		runtime.ReadMemStats(&statistics)
		return statistics.HeapAlloc
	}
	expression := strings.Repeat("a", 1024)
	made := 20000
	before := heapInUse()
	for index := range made {
		name := interpolation("${" + expression + string(rune('a'+index%26)) + "}")
		if index%1000 == 0 && fillInterpolations(name) != "${"+expression+string(rune('a'+index%26))+"}" {
			t.Fatalf("interpolation %d did not fill", index)
		}
	}
	after := heapInUse()
	if grown := int64(after) - int64(before); grown > 4<<20 {
		t.Errorf("the heap grew by %d bytes after %d interpolations of %d bytes, as if they were kept", grown, made, len(expression))
	}
}
