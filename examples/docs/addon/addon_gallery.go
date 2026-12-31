package addon

import "sort"

// addonGallery shows every addon's page as a card, in the order of the
// sidebar, so an addon with a page of its own is listed without a change
// here.
func addonGallery() IsComponent {
	var addons []DocumentationPage
	for _, page := range Pages() {
		if page.Section == Addons && page.Order > 0 {
			addons = append(addons, page)
		}
	}
	sort.SliceStable(addons, func(i, j int) bool { return addons[i].Order < addons[j].Order })
	cards := make([]IsComponent, 0, len(addons))
	for _, page := range addons {
		cards = append(cards, GalleryCard(page.Title, page.Summary, page.Path(), LuPuzzle(), MotionBlendLagoon))
	}
	return Motion(Gallery(cards...)).EntranceRise().Stagger(30)
}
