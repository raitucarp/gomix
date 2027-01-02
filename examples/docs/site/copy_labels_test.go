package site

import (
	"regexp"
	"strings"
	"testing"
)

// englishCopyLabels are what the copy buttons of gomix's clipboard and
// code block say in English.
var englishCopyLabels = []string{`aria-label="Copy to clipboard"`, `aria-label="Copy code"`, `title="Copy code"`}

// copyTrigger finds the copy buttons of clipboards in rendered markup.
var copyTrigger = regexp.MustCompile(`<button[^>]*data-part="trigger"[^>]*>`)

// Every copy button of the home page and of a code listing speaks the
// page's language, even beside code and cards written in English.
func TestCopyButtonsSpeakThePageLanguage(t *testing.T) {
	for _, language := range siteLanguages[1:] {
		for _, part := range []struct {
			name      string
			component IsComponent
		}{
			{"the hero", landingHero()},
			{"the proofs", landingProofs()},
			{"a code listing", CodeListing(landingCard)},
		} {
			rendered := part.component.Element().RenderIn(language)
			for _, english := range englishCopyLabels {
				if strings.Contains(rendered, english) {
					t.Errorf("%s in %s has the English %s", part.name, language, english)
				}
			}
			buttons := copyTrigger.FindAllString(rendered, -1)
			if len(buttons) == 0 {
				t.Errorf("%s in %s has no copy button", part.name, language)
			}
			for _, button := range buttons {
				if !strings.Contains(button, `aria-label="`) || strings.Contains(button, `aria-label=""`) {
					t.Errorf("a copy button of %s in %s is not named: %s", part.name, language, button)
				}
			}
		}
	}
}
