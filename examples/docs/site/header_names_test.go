package site

import (
	"html"
	"strings"
	"testing"

	"github.com/raitucarp/gomix/i18n"
)

// Every control of the bar, the menu and the footer that shows an icon
// alone on some screens is named for assistive technology, in each of the
// site's languages.
func TestIconControlsAreNamedInEveryLanguage(t *testing.T) {
	for _, language := range siteLanguages {
		for _, control := range []struct {
			name      string
			component IsComponent
			phrase    i18n.Phrase
		}{
			{"search trigger", searchTrigger(searchModal()), SiteMessages.Search()},
			{"menu button", menuButton(Drawer(siteMenuId)), SiteMessages.Menu()},
			{"brand", brand(), SiteMessages.GomixHome()},
			{"source link", sourceLink(), SiteMessages.GomixOnGitHub()},
			{"colour scheme toggle", colorSchemeToggle(), SiteMessages.DarkMode()},
		} {
			rendered := control.component.Element().RenderIn(language)
			want := `aria-label="` + html.EscapeString(control.phrase.In(language)) + `"`
			if !strings.Contains(rendered, want) {
				t.Errorf("%s in %s lacks %s: %s", control.name, language, want, rendered)
			}
			if strings.Contains(rendered, `aria-label=""`) {
				t.Errorf("%s in %s has an empty name: %s", control.name, language, rendered)
			}
		}
	}
}

// The search trigger's name is the label it shows on the widest screens,
// so it is not said twice, and the keys of its shortcut stay out of it.
func TestSearchTriggerIsNamedByItsLabel(t *testing.T) {
	for _, language := range siteLanguages {
		label := html.EscapeString(SiteMessages.Search().In(language))
		rendered := searchTrigger(searchModal()).Element().RenderIn(language)
		if strings.Count(rendered, `aria-label="`) != 1 || !strings.Contains(rendered, `aria-label="`+label+`"`) {
			t.Errorf("the trigger in %s is not named %q: %s", language, label, rendered)
		}
		if !strings.Contains(rendered, ">"+label+"</span>") {
			t.Errorf("the trigger in %s does not show %q: %s", language, label, rendered)
		}
	}
}
