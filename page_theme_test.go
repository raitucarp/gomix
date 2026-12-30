package gomix

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/theme"
	"github.com/raitucarp/gomix/theme/presets/openprops"
)

func TestPage_ThemeOverridesTheAppsTheme(t *testing.T) {
	openProps := openprops.Theme()
	app := newApplication(Web(
		PageAt("/plain"),
		PageAt("/page-theme", PageTheme(openProps), PageAt("/page-theme/child")),
		PageAt("/theme", Theme(openProps)),
	))
	router := app.getMuxRouter()

	// --gray-5 is an Open Props token the default theme does not define.
	const token = "--gray-5:"
	for path, want := range map[string]bool{
		"/plain":            false,
		"/page-theme":       true,
		"/page-theme/child": true,
		"/theme":            true,
	} {
		css := pageStyle(t, get(t, router, path).Body.String())
		if got := strings.Contains(css, token); got != want {
			t.Errorf("%s: has %s = %v, want %v", path, token, got, want)
		}
	}
	if app.web.theme != theme.Default {
		t.Errorf("a page's theme replaced the app's")
	}
}
