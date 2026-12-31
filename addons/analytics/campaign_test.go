package analytics_test

import (
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/raitucarp/gomix/addons/analytics"
)

const springNewsletter analytics.Source = "spring-newsletter"

// Link adds the campaign's parameters and keeps the address's own.
func TestCampaignLink(t *testing.T) {
	campaign := analytics.Campaign{Source: springNewsletter, Medium: analytics.MediumEmail, Name: "spring-sale", Content: "footer"}
	for address, want := range map[string]string{
		"https://example.com/shop/": "https://example.com/shop/?utm_campaign=spring-sale&utm_content=footer&utm_medium=email&utm_source=spring-newsletter",
		"/shop/?page=2#boots":       "/shop/?page=2&utm_campaign=spring-sale&utm_content=footer&utm_medium=email&utm_source=spring-newsletter#boots",
		"/shop/?utm_source=old":     "/shop/?utm_campaign=spring-sale&utm_content=footer&utm_medium=email&utm_source=spring-newsletter",
		"%zz":                       "%zz",
	} {
		if got := campaign.Link(address); got != want {
			t.Errorf("Link(%q) = %q, want %q", address, got, want)
		}
	}
}

// A campaign read from an address is the campaign written into it.
func TestCampaignRoundTrip(t *testing.T) {
	campaign := analytics.Campaign{
		Source: springNewsletter, Medium: analytics.MediumCostPerClick, Name: "spring-sale",
		Term: "boots", Content: "header", Identifier: "42", SourcePlatform: "search-ads-360",
		CreativeFormat: "banner", MarketingTactic: "prospecting",
	}
	parsed, err := url.Parse(campaign.Link("https://example.com/"))
	if err != nil {
		t.Fatal(err)
	}
	if got := analytics.CampaignFrom(parsed.Query()); got != campaign {
		t.Errorf("read %+v, want %+v", got, campaign)
	}
	request := httptest.NewRequest("GET", "/?utm_source=+partner+&utm_medium=referral&other=1", nil)
	if got := analytics.CampaignOf(request); got != (analytics.Campaign{Source: "partner", Medium: analytics.MediumReferral}) {
		t.Errorf("CampaignOf = %+v", got)
	}
	if !analytics.CampaignOf(httptest.NewRequest("GET", "/", nil)).IsEmpty() {
		t.Error("a request with no campaign has one")
	}
	if got := campaign.Values().Get(string(analytics.ParameterMarketingTactic)); got != "prospecting" {
		t.Errorf("Values holds %q for the tactic", got)
	}
}
