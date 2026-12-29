package element

import (
	"testing"

	"github.com/raitucarp/gomix/styles"
)

func TestElementsStyledAlikeShareAClass(t *testing.T) {
	red := func() styles.ApplyProp { return styles.CSSProperty("color", "red") }
	first := Div(Span()).Element().Style(red())
	second := P().Element().Id("other").Style(red())

	if first.ClassName() != second.ClassName() {
		t.Errorf("classes %q and %q differ for the same styles", first.ClassName(), second.ClassName())
	}
}

func TestDifferentStylesGetDifferentClasses(t *testing.T) {
	red := Div().Element().Style(styles.CSSProperty("color", "red"))
	blue := Div().Element().Style(styles.CSSProperty("color", "blue"))
	hoverRed := Div().Element().Style(styles.Hover(styles.CSSProperty("color", "red")))

	if red.ClassName() == blue.ClassName() || red.ClassName() == hoverRed.ClassName() {
		t.Errorf("classes red %q, blue %q, hover red %q are not all different",
			red.ClassName(), blue.ClassName(), hoverRed.ClassName())
	}
}

func TestStyleClassIgnoresContent(t *testing.T) {
	empty := Div().Element().Style(styles.CSSProperty("color", "red"))
	full := Div(Span(), Span()).Element().Style(styles.CSSProperty("color", "red"))

	if empty.ClassName() != full.ClassName() {
		t.Errorf("content changed the class: %q and %q", empty.ClassName(), full.ClassName())
	}
}

func TestClassPrefixIsPartOfTheClass(t *testing.T) {
	plain := Div().Element().Style(styles.CSSProperty("color", "red"))
	prefixed := Div().Element().PrefixCss("card").Style(styles.CSSProperty("color", "red"))

	if prefixed.ClassName()[:5] != "card-" || prefixed.ClassName()[5:] != plain.ClassName()[4:] {
		t.Errorf("prefixed class %q, plain class %q", prefixed.ClassName(), plain.ClassName())
	}
}
