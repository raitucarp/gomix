package site

import (
	"strings"
	"testing"
)

// A short element stays on one line; a wide one puts its attributes on
// lines of their own; a long value is cut; blocks nest by indentation.
func TestFormattedMarkup(t *testing.T) {
	if got := FormattedMarkup(P(Text("Hi")).Element()); got != "<p>Hi</p>" {
		t.Errorf("short element: %q", got)
	}
	wide := FormattedMarkup(Img().Src("/images/ferry.png").Alt("A ferry leaving the harbour at dawn").Width(320).Height(180).Element())
	if !strings.HasPrefix(wide, "<img\n  src=\"/images/ferry.png\"\n  alt=") {
		t.Errorf("wide element: %q", wide)
	}
	long := FormattedMarkup(Img().Src(strings.Repeat("a", 200)).Element())
	if !strings.Contains(long, "…") || len(long) > 120 {
		t.Errorf("long value: %q", long)
	}
	empty := FormattedMarkup(TextArea().Name("message").Placeholder("Anything we should know before you travel?").Rows(3).Element())
	if !strings.HasSuffix(empty, "></textarea>") {
		t.Errorf("wide empty element: %q", empty)
	}
	nested := FormattedMarkup(Ul(Li(Text("One")), Li(Text("Two"))).Element())
	if nested != "<ul>\n  <li>One</li>\n  <li>Two</li>\n</ul>" {
		t.Errorf("nested: %q", nested)
	}
}
