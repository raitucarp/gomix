package handbook

// Pager links to the chapters before and after the one being read, so
// the handbook can be read through like a book. The link to the next
// chapter keeps to the right, even on the first page, where it is alone.
func Pager(chapter Chapter) IsComponent {
	previous, next := chapter.neighbours()
	links := []IsComponent{}
	if previous != nil {
		links = append(links, Button(LuArrowLeft(), Text(previous.Title)).AsLink(previous.Path()).VariantOutline())
	}
	if next != nil {
		links = append(links, Button(Text(next.Title), LuArrowRight()).AsLink(next.Path()).VariantOutline().Component().MsAuto())
	}
	return Stack(links...).DirectionRow().Gap(4)
}
