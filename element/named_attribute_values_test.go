package element

import (
	"strings"
	"testing"
)

func TestEnumeratedAttributesWriteTheValueTheirMethodNames(t *testing.T) {
	for _, test := range []struct {
		name    string
		element *HtmlElement
		want    string
	}{
		{"spellcheck", Div().Element().Spellcheck(), `spellcheck="true"`},
		{"no spellcheck", Div().Element().NoSpellcheck(), `spellcheck="false"`},
		{"spellcheck again", Div().Element().NoSpellcheck().Spellcheck(), `spellcheck="true"`},
		{"content editable", Div().Element().ContentEditable(), `contenteditable="true"`},
		{"plain text only", Div().Element().ContentEditablePlainTextOnly(), `contenteditable="plaintext-only"`},
		{"not content editable", Div().Element().ContentEditable().NotContentEditable(), `contenteditable="false"`},
		{"autocorrect", Div().Element().AutoCorrect(), `autocorrect="on"`},
		{"no autocorrect", Div().Element().AutoCorrect().NoAutoCorrect(), `autocorrect="off"`},
		{"writing suggestions", Div().Element().WritingSuggestions(), `writingsuggestions="true"`},
		{"no writing suggestions", Div().Element().NoWritingSuggestions(), `writingsuggestions="false"`},
		{"popover", Div().Element().PopoverManual().Popover(), `popover=""`},
		{"manual popover", Div().Element().PopoverManual(), `popover="manual"`},
		{"hint popover", Div().Element().Popover().PopoverHint(), `popover="hint"`},
		{"hidden", Div().Element().HiddenUntilFound().Hidden(), `hidden=""`},
		{"hidden until found", Div().Element().Hidden().HiddenUntilFound(), `hidden="until-found"`},
		{"email keyboard", Div().Element().InputModeEmail(), `inputmode="email"`},
		{"enter key hint", Div().Element().EnterKeyHintSend(), `enterkeyhint="send"`},
	} {
		got := test.element.Render()
		if !strings.Contains(got, test.want) {
			t.Errorf("%s: %s lacks %s", test.name, got, test.want)
		}
		attribute, _, _ := strings.Cut(test.want, "=")
		if strings.Count(got, attribute+"=") != 1 {
			t.Errorf("%s: %s writes %s more than once", test.name, got, attribute)
		}
	}
}

func TestInheritingLeavesTheAttributeOut(t *testing.T) {
	for _, test := range []struct {
		element   *HtmlElement
		attribute string
	}{
		{Div().Element().NoSpellcheck().InheritSpellcheck(), "spellcheck"},
		{Div().Element().ContentEditable().InheritContentEditable(), "contenteditable"},
		{Div().Element().NoAutoCorrect().InheritAutoCorrect(), "autocorrect"},
		{Div().Element().NoWritingSuggestions().InheritWritingSuggestions(), "writingsuggestions"},
	} {
		if got := test.element.Render(); strings.Contains(got, test.attribute) {
			t.Errorf("%s still writes %s", got, test.attribute)
		}
	}
}
