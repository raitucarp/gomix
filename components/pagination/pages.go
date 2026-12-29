package pagination

// ellipsis stands for a run of pages left out of a page range.
const ellipsis = 0

// pageRange returns the page numbers to show for page out of total pages:
// boundary pages at each end, sibling pages on each side of page, and
// ellipsis where pages are left out. Once there are enough pages to leave
// some out, it always returns the same number of entries, so the controls
// do not shift as the reader pages. scripts/gomixPagination.js computes
// the same range in the browser.
func pageRange(page int, total int, sibling int, boundary int) []int {
	if total <= 2*boundary+2*sibling+3 {
		return numbers(1, total)
	}
	page = max(1, min(page, total))
	startPages := numbers(1, min(boundary, total))
	endPages := numbers(max(total-boundary+1, boundary+1), total)
	siblingsStart := max(min(page-sibling, total-boundary-2*sibling-1), boundary+2)
	siblingsEnd := min(max(page+sibling, boundary+2*sibling+2), total-boundary-1)

	pages := startPages
	if siblingsStart > boundary+2 {
		pages = append(pages, ellipsis)
	} else if boundary+1 < total-boundary {
		pages = append(pages, boundary+1)
	}
	pages = append(pages, numbers(siblingsStart, siblingsEnd)...)
	if siblingsEnd < total-boundary-1 {
		pages = append(pages, ellipsis)
	} else if total-boundary > boundary {
		pages = append(pages, total-boundary)
	}
	return append(pages, endPages...)
}

// numbers returns first, first+1, ..., last.
func numbers(first int, last int) []int {
	var list []int
	for number := first; number <= last; number++ {
		list = append(list, number)
	}
	return list
}
