package element

import (
	"strings"
	"testing"
)

type number int

func (n number) String() string { return string(rune('0' + n)) }

// Accept, Min and MinLength write their attributes on the types that take
// them, and Accept writes nothing on others.
func TestInputAcceptAndMinimums(t *testing.T) {
	file := Input().Type(FileInputType).Accept(InputImage, InputFileExtension(".pdf")).Element().Render()
	if !strings.Contains(file, `accept="image/*,.pdf"`) {
		t.Errorf("file input renders %s, want accept=\"image/*,.pdf\"", file)
	}
	if text := Input().Accept(InputImage).Element().Render(); strings.Contains(text, "accept") {
		t.Errorf("text input renders %s, want no accept", text)
	}
	ranged := Input().Type(NumberInputType).Min(number(1)).Max(number(9)).MinLength(2).Element().Render()
	for _, want := range []string{`min="1"`, `max="9"`, `minlength="2"`} {
		if !strings.Contains(ranged, want) {
			t.Errorf("number input renders %s, want %s", ranged, want)
		}
	}
}

// Html's Lang writes the document's language.
func TestHtmlLang(t *testing.T) {
	if rendered := Html().Lang(LangEnglish).Render(); !strings.Contains(rendered, `lang="en"`) {
		t.Errorf("Html renders %s, want lang=\"en\"", rendered)
	}
}
