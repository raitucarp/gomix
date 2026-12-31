package analytics_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/raitucarp/gomix"
	"github.com/raitucarp/gomix/addons/analytics"
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// generate builds a one-page static site with addons and returns its page.
func generate(t *testing.T, body func() components.IsComponent, addons ...gomix.AppParam) string {
	t.Helper()
	page, _ := generateInto(t, body, addons...)
	return page
}

// sharedScript is the address of a shared script a page links.
var sharedScript = regexp.MustCompile(`src="?(/public/js/[^"> ]+)`)

// generateWithScripts builds a one-page static site with addons and
// returns its page followed by the shared scripts it links.
func generateWithScripts(t *testing.T, body func() components.IsComponent, addons ...gomix.AppParam) string {
	t.Helper()
	page, directory := generateInto(t, body, addons...)
	runs := page
	for _, match := range sharedScript.FindAllStringSubmatch(page, -1) {
		script, err := os.ReadFile(filepath.Join(directory, filepath.FromSlash(match[1])))
		if err != nil {
			t.Fatal(err)
		}
		runs += "\n" + string(script)
	}
	return runs
}

// generateInto builds a one-page static site with addons and returns its
// page and the folder it was written to.
func generateInto(t *testing.T, body func() components.IsComponent, addons ...gomix.AppParam) (string, string) {
	t.Helper()
	directory := t.TempDir()
	gomix.App(
		gomix.Static(directory),
		gomix.Web(
			gomix.WebAddons(addons...),
			gomix.PageAt("/", gomix.PageComponent(func(*gomix.Page) components.IsComponent { return body() })),
		),
	)
	page, err := os.ReadFile(filepath.Join(directory, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	return string(page), directory
}

// bodyStart begins every test page's body. The page is minified, which
// may leave out the body's tags.
const bodyStart = "the-body-starts-here"

func text() components.IsComponent { return element.Text(bodyStart) }

// head is the part of a page before its body, without the addon's script,
// which names every attribute.
func head(page string) string {
	before, _, _ := strings.Cut(page, bodyStart)
	return withoutScript(before)
}

// withoutScript leaves out the scripts with no attributes: the addon's.
func withoutScript(page string) string {
	for {
		start := strings.Index(page, "<script>")
		if start < 0 {
			return page
		}
		end := strings.Index(page[start:], "</script>")
		if end < 0 {
			return page
		}
		page = page[:start] + page[start+end+len("</script>"):]
	}
}

// The addon writes its script once, even when installed twice. Pages
// link it as a shared script.
func TestAddonWritesItsScriptOnce(t *testing.T) {
	page := generateWithScripts(t, text,
		analytics.Addon(analytics.Beacon("/hit")),
		analytics.Addon(analytics.Beacon("/other")),
	)
	if count := strings.Count(page, "window.gomixAnalytics"); count != 2 {
		// The script names window.gomixAnalytics twice: once to check, once to set.
		t.Errorf("the page holds the script %d times over", count/2)
	}
	if strings.Contains(page, "/other") {
		t.Error("the second addon's settings were written")
	}
}

// tags renders the tags written for settings, without the script.
func tags(settings ...analytics.Setting) string {
	return withoutScript(analytics.OnThisPage(settings...).Element().Render())
}

// Every provider is written in the head as an inert tag the browser does
// not run, so nothing loads before the script has checked the visitor's
// choices.
func TestProvidersAreWrittenInert(t *testing.T) {
	page := head(generate(t, text, analytics.Addon(
		analytics.Plausible("https://plausible.io/js/pa-test.js"),
		analytics.Umami("https://cloud.umami.is/script.js", "94db1cb1"),
		analytics.GoogleAnalytics("G-TEST"),
		analytics.Beacon("/hit"),
	)))
	// The page is minified, which leaves out the quotes around single words.
	for _, kind := range []string{"plausible", "umami", "google-analytics", "beacon"} {
		if !strings.Contains(page, `data-analytics-provider=`+kind) {
			t.Errorf("no %s tag in the head", kind)
		}
	}
	if strings.Contains(page, ` src=https://plausible.io`) || strings.Contains(page, ` src=https://www.googletagmanager.com`) {
		t.Error("a provider's script is loaded directly")
	}
	if count := strings.Count(page, `type=text/plain`); count != 4 {
		t.Errorf("%d inert tags, want 4", count)
	}
}

// Each provider's options are written where analytics.js reads them, and
// its own attributes where its script reads them.
func TestProviderOptions(t *testing.T) {
	for name, test := range map[string]struct {
		setting analytics.Setting
		want    []string
		absent  []string
	}{
		"plausible": {
			analytics.Plausible("https://plausible.io/js/pa-test.js").OutboundLinks().FileDownloads().Endpoint("/proxy/event"),
			[]string{
				`data-analytics-source="https://plausible.io/js/pa-test.js"`,
				`&#34;outboundLinks&#34;:true`, `&#34;fileDownloads&#34;:true`, `&#34;endpoint&#34;:&#34;/proxy/event&#34;`,
			},
			[]string{"data-analytics-after-consent", "formSubmissions"},
		},
		"plausible after consent": {
			analytics.Plausible("https://plausible.io/js/pa-test.js").AfterConsent(),
			[]string{"data-analytics-after-consent"},
			[]string{"data-analytics-options"},
		},
		"umami": {
			analytics.Umami("https://cloud.umami.is/script.js", "94db1cb1").Domains("example.com", "www.example.com").Tag("variant-b").ExcludeSearch(),
			[]string{
				`data-website-id="94db1cb1"`, `data-domains="example.com,www.example.com"`,
				`data-tag="variant-b"`, `data-exclude-search="true"`,
			},
			[]string{"data-exclude-hash", "data-host-url", "data-analytics-after-consent"},
		},
		"google analytics": {
			analytics.GoogleAnalytics("G-TEST").UrlPassthrough(),
			[]string{
				`data-analytics-source="https://www.googletagmanager.com/gtag/js?id=G-TEST"`,
				`data-analytics-after-consent`, `&#34;identifier&#34;:&#34;G-TEST&#34;`, `&#34;urlPassthrough&#34;:true`,
			},
			[]string{"advancedConsentMode"},
		},
		"beacon": {
			analytics.Beacon("/analytics/hit"),
			[]string{`&#34;endpoint&#34;:&#34;/analytics/hit&#34;`},
			[]string{"data-analytics-source", "data-analytics-after-consent"},
		},
	} {
		page := tags(test.setting)
		for _, want := range test.want {
			if !strings.Contains(page, want) {
				t.Errorf("%s: want %s in %s", name, want, page)
			}
		}
		for _, absent := range test.absent {
			if strings.Contains(page, absent) {
				t.Errorf("%s: %s should be absent", name, absent)
			}
		}
	}
}

// The page's settings name the consent cookie and its lifetime, and the
// choices given.
func TestSettings(t *testing.T) {
	plain := tags(analytics.Beacon("/hit"))
	if !strings.Contains(plain, `{"cookie":"gomix-analytics-consent","lifetimeInDays":182}`) {
		t.Errorf("the settings do not name the cookie: %s", plain)
	}
	if strings.Contains(plain, "dryRun") || strings.Contains(plain, "respectDoNotTrack") {
		t.Error("choices not made are written")
	}
	chosen := tags(analytics.DryRun(), analytics.RespectDoNotTrack(), analytics.Beacon("/hit"))
	for _, want := range []string{"dryRun", "respectDoNotTrack"} {
		if !strings.Contains(chosen, want) {
			t.Errorf("the settings do not hold %s", want)
		}
	}
}

// OnThisPage writes the same tags and script inside the page's body.
func TestOnThisPage(t *testing.T) {
	page := generate(t, func() components.IsComponent {
		return element.Div(element.Text(bodyStart), analytics.OnThisPage(analytics.Beacon("/hit")))
	})
	_, body, _ := strings.Cut(page, bodyStart)
	for _, want := range []string{"data-analytics-settings", "data-analytics-provider=beacon", "window.gomixAnalytics"} {
		if !strings.Contains(body, want) {
			t.Errorf("want %s in the body", want)
		}
	}
	if strings.Contains(head(page), "data-analytics") {
		t.Error("OnThisPage wrote into the head")
	}
}
