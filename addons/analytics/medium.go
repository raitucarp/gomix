package analytics

// Medium is how a visit was sent. Google Analytics sorts visits into its
// channels by these values, so prefer one of the constants below.
type Medium string

// The mediums Google Analytics sorts into its default channels.
const (
	// MediumCostPerClick is a paid search or social ad, paid by the click.
	MediumCostPerClick Medium = "cpc"
	// MediumCostPerMille is an ad paid by the thousand views.
	MediumCostPerMille Medium = "cpm"
	// MediumDisplay is a banner or other display ad.
	MediumDisplay Medium = "display"
	// MediumEmail is an email or a newsletter.
	MediumEmail Medium = "email"
	// MediumSocial is an unpaid post on a social network.
	MediumSocial Medium = "social"
	// MediumAffiliate is a link from an affiliate.
	MediumAffiliate Medium = "affiliate"
	// MediumReferral is a link from another site.
	MediumReferral Medium = "referral"
	// MediumOrganic is an unpaid search result.
	MediumOrganic Medium = "organic"
	// MediumAudio is an audio ad, such as on a podcast.
	MediumAudio Medium = "audio"
	// MediumTextMessage is a text message.
	MediumTextMessage Medium = "sms"
	// MediumPushNotification is a push notification.
	MediumPushNotification Medium = "push"
)
