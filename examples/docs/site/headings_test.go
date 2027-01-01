package site

import (
	"strings"
	"testing"
)

// A heading in a tab panel, such as an example's, is not the page's.
func TestHeadingsLeaveOutTabPanels(t *testing.T) {
	panel := Div(H2(Text("In the example"))).Element()
	panel.RoleTabPanel()
	article := Div(H2(Text("Install")), panel, H3(Text("Usage"))).Element()
	found := headingsOf(article)
	if len(found) != 2 || found[0].id != "install" || found[1].id != "usage" {
		t.Errorf("headings: %+v", found)
	}
}

// The contents say a heading's phrase as the heading does, in the page's
// language, and its anchor comes from the source language.
func TestHeadingsKeepTheirPhrases(t *testing.T) {
	article := Div(Subheading(SiteMessages.Examples())).Element()
	found := headingsOf(article)
	if len(found) != 1 || found[0].id != "examples" {
		t.Fatalf("headings: %+v", found)
	}
	if words := found[0].words().Render(); !strings.Contains(words, "data-gomix-phrase") {
		t.Errorf("the contents lost the phrase: %s", words)
	}
}

// A heading written in English, on a page in another language, stays
// English in the contents, where the page's language would otherwise
// claim it.
func TestHeadingsKeepTheirLanguage(t *testing.T) {
	english := H2(Text("Opening a dialog without JavaScript")).Element().InLanguage(LanguageEnglish)
	section := Div(H3(Text("Sizes"))).Element().InLanguage(LanguageEnglish)
	article := Div(english, section, Subheading(SiteMessages.Examples())).Element()
	found := headingsOf(article)
	if len(found) != 3 {
		t.Fatalf("headings: %+v", found)
	}
	for _, index := range []int{0, 1} {
		if words := found[index].words().Render(); !strings.Contains(words, `lang="en"`) {
			t.Errorf("heading %d lost its language: %s", index, words)
		}
	}
	if words := found[2].words().Render(); strings.Contains(words, `lang=`) {
		t.Errorf("a phrase took a language of its own: %s", words)
	}
}
