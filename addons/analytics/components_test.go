package analytics_test

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/addons/analytics"
	"github.com/raitucarp/gomix/element"
)

const plan analytics.PropertyName = "plan"

// Analytics marks a component with its event and details.
func TestTrackingMarksTheEvent(t *testing.T) {
	rendered := analytics.Analytics(element.Button(element.Text("Start"))).
		EventSignUp().
		Property(plan, "team").
		Property(plan, "business").
		Render()
	for _, want := range []string{
		`data-analytics-event="sign_up"`,
		`data-analytics-properties="{&#34;plan&#34;:&#34;business&#34;}"`,
	} {
		if !strings.Contains(rendered, want) {
			t.Errorf("want %s in %s", want, rendered)
		}
	}
	opener := analytics.Analytics(element.Button(element.Text("Privacy choices"))).OpensConsentBanner().Render()
	if !strings.Contains(opener, "data-analytics-consent-open") {
		t.Errorf("the opener is not marked: %s", opener)
	}
}

// The banner is a region named by its title, hidden until the script
// shows it, with two buttons of the same look.
func TestConsentBanner(t *testing.T) {
	rendered := analytics.ConsentBanner(element.Text("Count this visit?"), element.Text("We count visits.")).
		Answers(element.Text("Allow"), element.Text("Refuse")).
		Render()
	for _, want := range []string{
		"<section", `aria-labelledby="gomix-analytics-consent-title"`, `id="gomix-analytics-consent-title"`,
		"hidden", "data-analytics-consent-banner", `data-placement="fixed"`,
		`data-analytics-consent-answer="granted"`, `data-analytics-consent-answer="denied"`,
		"Count this visit?", "We count visits.", "Allow", "Refuse",
	} {
		if !strings.Contains(rendered, want) {
			t.Errorf("want %s in %s", want, rendered)
		}
	}
	if count := strings.Count(rendered, `data-variant="outline"`); count != 2 {
		t.Errorf("%d outline buttons, want both answers alike", count)
	}
	if strings.Index(rendered, "granted") > strings.Index(rendered, "denied") {
		t.Error("the answers are out of order")
	}
	inline := analytics.ConsentBanner(element.Text("t"), element.Text("m")).PlacementInline().Render()
	if !strings.Contains(inline, `data-placement="inline"`) {
		t.Errorf("the inline banner is not marked: %s", inline)
	}
}

// The log is a labelled log region the script writes into.
func TestLog(t *testing.T) {
	rendered := analytics.Log("What analytics sent").Element().Render()
	for _, want := range []string{"<ol", `role="log"`, `aria-label="What analytics sent"`, "data-analytics-log"} {
		if !strings.Contains(rendered, want) {
			t.Errorf("want %s in %s", want, rendered)
		}
	}
}
