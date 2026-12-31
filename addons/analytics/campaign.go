package analytics

import "net/url"

// Campaign says where a visit came from: the source, medium and campaign
// of a link, written into it as UTM parameters, which every analytics
// provider reads. Source, Medium and Name are what reports group visits
// by; the rest refine them.
//
// Lowercase values keep reports tidy: providers count Newsletter and
// newsletter as two sources.
type Campaign struct {
	// Source is who sent the visit: a site, a newsletter, a partner.
	Source Source
	// Medium is how: an email, a paid search ad, a social post.
	Medium Medium
	// Name is the campaign: a launch, a sale, a season.
	Name string
	// Term is the paid search keyword the ad was bought for.
	Term string
	// Content tells apart links of one campaign that point to the same
	// page, such as the header and the footer of an email.
	Content string
	// Identifier is the campaign's identifier in an ad platform, which
	// Google Analytics joins with imported cost data.
	Identifier string
	// SourcePlatform is the platform that bought the visit, such as
	// Search Ads 360 or Display & Video 360.
	SourcePlatform string
	// CreativeFormat is the format of the ad, such as a banner or a video.
	CreativeFormat string
	// MarketingTactic is how the ad was targeted, such as remarketing or
	// prospecting.
	MarketingTactic string
}

// fields pairs each parameter with the campaign's value for it.
func (campaign Campaign) fields() []campaignField {
	return []campaignField{
		{ParameterSource, string(campaign.Source)},
		{ParameterMedium, string(campaign.Medium)},
		{ParameterName, campaign.Name},
		{ParameterTerm, campaign.Term},
		{ParameterContent, campaign.Content},
		{ParameterIdentifier, campaign.Identifier},
		{ParameterSourcePlatform, campaign.SourcePlatform},
		{ParameterCreativeFormat, campaign.CreativeFormat},
		{ParameterMarketingTactic, campaign.MarketingTactic},
	}
}

// campaignField is one parameter of a campaign and its value.
type campaignField struct {
	parameter Parameter
	value     string
}

// Values are the campaign's parameters, leaving out those it has no value
// for.
func (campaign Campaign) Values() url.Values {
	values := url.Values{}
	for _, field := range campaign.fields() {
		if field.value != "" {
			values.Set(string(field.parameter), field.value)
		}
	}
	return values
}

// IsEmpty tells whether the campaign has no value at all, as for a visit
// that came from no campaign.
func (campaign Campaign) IsEmpty() bool {
	return campaign == Campaign{}
}

// Link adds the campaign's parameters to address, keeping its own query
// and fragment, and replacing campaign parameters it already has:
//
//	Campaign{Source: SpringNewsletter, Medium: MediumEmail, Name: "spring-sale"}.
//		Link("https://example.com/shop/")
//	// https://example.com/shop/?utm_campaign=spring-sale&utm_medium=email&utm_source=spring-newsletter
//
// An address that cannot be parsed is returned as it is.
func (campaign Campaign) Link(address string) string {
	parsed, err := url.Parse(address)
	if err != nil {
		return address
	}
	query := parsed.Query()
	for _, field := range campaign.fields() {
		if field.value != "" {
			query.Set(string(field.parameter), field.value)
		}
	}
	parsed.RawQuery = query.Encode()
	return parsed.String()
}
