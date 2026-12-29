package gomix_test

import (
	"regexp"
	"testing"

	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/styles"
)

func styledBox() *element.HtmlElement {
	return element.Element(element.Div(element.Text("box"))).Style(
		styles.Flex(),
		styles.TextWhite(),
		styles.CursorPointer(),
		styles.Hover(styles.TextRed(500), styles.Underline()),
		styles.Md(styles.Block(), styles.Text2xl()),
		styles.Dark(styles.BgSlate(950)),
	)
}

func TestElementStyle_DeterministicClassName(t *testing.T) {
	first := styledBox()
	want := first.Render()

	for range 50 {
		if got := styledBox().Render(); got != want {
			t.Fatalf("styled output differs between builds:\nfirst: %s\nlater: %s", want, got)
		}
	}
}

func TestElementStyle_ClassNameFormat(t *testing.T) {
	className := styledBox().ClassName()

	if !regexp.MustCompile(`^css-[0-9a-f]{8}$`).MatchString(className) {
		t.Errorf("unexpected class name %q", className)
	}
}
