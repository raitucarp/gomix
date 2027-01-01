package analytics

import (
	"strings"
	"testing"
)

// analytics.js names every attribute, provider and answer the Go side
// writes, by the same words.
func TestScriptNamesWhatGoWrites(t *testing.T) {
	names := []string{
		eventAttribute, propertiesAttribute, bannerAttribute, answerAttribute, opensBannerAttribute,
		settingsAttribute, providerAttribute, sourceAttribute, optionsAttribute, afterConsentAttribute, logAttribute,
		string(kindPlausible), string(kindUmami), string(kindGoogleAnalytics), string(kindBeacon),
		string(ConsentGranted), string(ConsentDenied), string(HitPageView), string(HitEvent),
	}
	for _, name := range names {
		if !strings.Contains(runtime, name) {
			t.Errorf("analytics.js does not name %s", name)
		}
	}
}
