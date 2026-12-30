package site

import (
	"strings"
	"testing"
)

// The script must read the attribute LazyStylesheet writes.
func TestLazyStylesheetScriptReadsItsAttribute(t *testing.T) {
	if !strings.Contains(lazyStylesheetsScript, "["+lazyStylesheetAttribute+"]") {
		t.Errorf("the lazy stylesheet script does not select [%s]", lazyStylesheetAttribute)
	}
}

func TestLazyStylesheetWritesTheAddress(t *testing.T) {
	element := LazyStylesheet(Div().Element(), "https://example.com/font.css")
	if got := element.Render(); !strings.Contains(got, lazyStylesheetAttribute+`="https://example.com/font.css"`) {
		t.Errorf("rendered %s", got)
	}
}
