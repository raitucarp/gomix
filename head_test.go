package gomix

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

func TestHeadParametersReachEveryPage(t *testing.T) {
	app := newApplication(Web(
		Favicon("/favicon.svg"),
		Favicon("/favicon.png"),
		AppleTouchIcon("/apple-touch-icon.png"),
		BrowserColor("#ffffff", "#111111"),
		Description("A site about bread."),
		Head(element.Link().Rel(element.RelAlternate).Href("/feed.xml").Type("application/atom+xml")),
		PageAt("/", PageComponent(func(*Page) components.IsComponent { return element.P(element.Text("home")) })),
		PageAt("/rye", PageDescription("Rye bread, step by step."),
			PageHead(element.Link().Rel(element.RelPrefetch).Href("/next")),
			PageComponent(func(*Page) components.IsComponent { return element.P(element.Text("rye")) })),
	))
	router := app.getMuxRouter()

	home := get(t, router, "/").Body.String()
	for _, want := range []string{
		`<link rel=icon href=/favicon.svg type=image/svg+xml>`,
		`<link rel=icon href=/favicon.png type=image/png>`,
		`<link rel=apple-touch-icon href=/apple-touch-icon.png>`,
		`<meta name=theme-color content="#ffffff" media="(prefers-color-scheme: light)">`,
		`<meta name=theme-color content="#111111" media="(prefers-color-scheme: dark)">`,
		`<meta name=description content="A site about bread.">`,
		`<link rel=alternate href=/feed.xml type=application/atom+xml>`,
	} {
		if !strings.Contains(home, want) {
			t.Errorf("home page misses %s in:\n%.1200s", want, home)
		}
	}
	if strings.Contains(home, "/next") {
		t.Error("a page's own head element reached another page")
	}

	rye := get(t, router, "/rye").Body.String()
	if !strings.Contains(rye, `<meta name=description content="Rye bread, step by step.">`) || strings.Contains(rye, "A site about bread.") {
		t.Errorf("the page's own description must replace the app's:\n%.1200s", rye)
	}
	if !strings.Contains(rye, `<link rel=prefetch href=/next>`) || !strings.Contains(rye, "/favicon.svg") {
		t.Errorf("the page must have the app's head elements and its own:\n%.1200s", rye)
	}
}

func TestIconMediaType(t *testing.T) {
	for address, want := range map[string]string{
		"/favicon.svg":      "image/svg+xml",
		"/icons/logo.PNG":   "image/png",
		"/favicon.ico?v=2":  "image/x-icon",
		"/favicon.webp":     "",
		"https://x.test/a/": "",
	} {
		if got := iconMediaType(address); got != want {
			t.Errorf("iconMediaType(%q) = %q, want %q", address, got, want)
		}
	}
}
