package handbook

// Sidebar lists every chapter under its part, marking the one being read.
// It is a navigation landmark with a heading, so a screen reader can jump
// to it and hear what it is.
func Sidebar(current Chapter) IsComponent {
	parts := []IsComponent{VisuallyHidden(Heading(Text("Chapters")))}
	for _, part := range []string{gettingStarted, reference} {
		links := []IsComponent{StyledText(Text(part)).ToneMuted().SizeSmall().Component().FontBold()}
		for _, chapter := range chapters {
			if chapter.Part != part {
				continue
			}
			link := Link(Text(chapter.Title)).Href(chapter.Path())
			if chapter == current {
				link = link.Current().PaletteTeal()
			}
			links = append(links, link)
		}
		parts = append(parts, Stack(links...).Gap(2))
	}
	return Box(Stack(parts...).Gap(6)).AsNavigation()
}
