package icon

// gallery shows icons, each with its Go name under it. Its parts are
// styled by galleryRecipe, whose CSS a page includes once however many
// icons it shows.
func gallery(icons []GalleryIcon) *HtmlElement {
	grid := galleryRecipe.Part(Ul().Element(), RootPart)
	for _, entry := range icons {
		picture := entry.Icon().Element()
		picture.AddAttribute("width", galleryIconSize)
		picture.AddAttribute("height", galleryIconSize)
		picture.AddAttribute("aria-hidden", "true")
		grid.Children(galleryRecipe.Part(Li(picture, Small(Text(entry.Name))).Element(), galleryCell))
	}
	return grid
}

// galleryIconSize is the width and height of a gallery icon, in pixels.
const galleryIconSize = "28"
