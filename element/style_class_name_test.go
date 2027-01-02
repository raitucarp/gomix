package element

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/internal/generatedname"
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

// A class for styles that select a generated name hashes without the
// name's number and ends with the name, which the page numbers: it reads
// the same whenever the name was declared, and tells apart styles alike
// but for their names.
func TestStylesNamingAGeneratedNameEndWithIt(t *testing.T) {
	styledFor := func(name string) *HtmlElement {
		return Div().Element().Style(styles.Data(styles.SelectorParam(strings.ToLower(name)+`="open"`), styles.CSSProperty("color", "red")))
	}
	first, second := styledFor(generatedname.New("Machine")), styledFor(generatedname.New("Machine"))
	if first.ClassName() == second.ClassName() {
		t.Errorf("styles for two names share the class %q", first.ClassName())
	}
	numbered := func(element *HtmlElement) string {
		return generatedname.StartDocument().Rewrite(element.ClassName())
	}
	if numbered(first) != numbered(second) || !strings.HasSuffix(numbered(first), "-1") {
		t.Errorf("the classes read %q and %q once numbered", numbered(first), numbered(second))
	}
}
