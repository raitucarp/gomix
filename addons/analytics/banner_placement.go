package analytics

// BannerPlacement is where the consent banner shows.
type BannerPlacement string

// The places the consent banner may show.
const (
	// PlacementFixed shows the banner at the foot of the window, over the
	// page, wherever the visitor scrolls.
	PlacementFixed BannerPlacement = "fixed"
	// PlacementInline shows the banner where it stands in the page, such as
	// in an example.
	PlacementInline BannerPlacement = "inline"
)
