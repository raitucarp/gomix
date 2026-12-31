package analytics

import (
	"net/http"
	"net/url"
	"strings"
)

// CampaignOf reads the campaign a request's address carries, such as to
// greet visitors from a newsletter or keep the campaign with a sign-up.
func CampaignOf(request *http.Request) Campaign {
	return CampaignFrom(request.URL.Query())
}

// CampaignFrom reads a campaign from the parameters of an address, such
// as a request's query. Values are trimmed of spaces; a parameter given
// twice counts once, by its first value.
func CampaignFrom(values url.Values) Campaign {
	read := func(parameter Parameter) string {
		return strings.TrimSpace(values.Get(string(parameter)))
	}
	return Campaign{
		Source:          Source(read(ParameterSource)),
		Medium:          Medium(read(ParameterMedium)),
		Name:            read(ParameterName),
		Term:            read(ParameterTerm),
		Content:         read(ParameterContent),
		Identifier:      read(ParameterIdentifier),
		SourcePlatform:  read(ParameterSourcePlatform),
		CreativeFormat:  read(ParameterCreativeFormat),
		MarketingTactic: read(ParameterMarketingTactic),
	}
}
