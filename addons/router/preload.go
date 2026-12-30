package router

// Preload says when the router fetches a link's page, ahead of the click.
type Preload string

const (
	// PreloadOnIntent fetches the page as the pointer rests on the link,
	// or the link takes focus or a touch: most pages arrive before the
	// click. It is the default.
	PreloadOnIntent Preload = "intent"
	// PreloadOnSight fetches the page as soon as the link scrolls into
	// view, for the few links a reader is all but sure to follow.
	PreloadOnSight Preload = "sight"
	// PreloadNever fetches the page only on the click, for pages that
	// are costly to make.
	PreloadNever Preload = "never"
)

// Preload says when the pages of the links in the element are fetched:
// the element itself, if it is a link, and every link inside it. A
// reader who asks to save data gets no preloading.
func (navigation *Navigation) Preload(preload Preload) *Navigation {
	return navigation.set("data-router-preload", string(preload))
}
