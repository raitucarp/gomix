package analytics

import (
	"net/url"
	"time"
)

// hitPayload is a hit as analytics.js sends it, by its names there.
type hitPayload struct {
	Kind       HitKind                 `json:"kind"`
	Event      EventName               `json:"event"`
	Properties map[PropertyName]string `json:"properties"`
	Path       string                  `json:"path"`
	Referrer   string                  `json:"referrer"`
	// Campaign is the campaign parameters of the page's address, as a
	// query.
	Campaign    string `json:"campaign"`
	Language    string `json:"language"`
	ScreenWidth int    `json:"screenWidth"`
}

// hit reads the payload into a Hit, received at received, and tells
// whether it is one the beacon could have sent.
func (payload hitPayload) hit(received time.Time) (Hit, bool) {
	campaign, err := url.ParseQuery(payload.Campaign)
	if err != nil {
		return Hit{}, false
	}
	hit := Hit{
		Kind:        payload.Kind,
		Event:       payload.Event,
		Properties:  payload.Properties,
		Path:        payload.Path,
		Referrer:    payload.Referrer,
		Campaign:    CampaignFrom(campaign),
		Language:    payload.Language,
		ScreenWidth: payload.ScreenWidth,
		Received:    received,
	}
	switch hit.Kind {
	case HitPageView:
		return hit, hit.Path != "" && hit.Event == ""
	case HitEvent:
		return hit, hit.Path != "" && hit.Event != ""
	}
	return hit, false
}
