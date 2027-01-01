package contacts

// pageOf is the contacts one page shows, and the page itself, kept within
// the pages there are: a page before the first is the first, and one after
// the last is the last.
func pageOf(contacts []Contact, page int) ([]Contact, int) {
	pages := max(1, (len(contacts)+pageSize-1)/pageSize)
	page = min(max(page, 1), pages)
	first := (page - 1) * pageSize
	last := min(first+pageSize, len(contacts))
	return contacts[first:last], page
}
