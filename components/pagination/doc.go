// Package pagination renders pagination: the controls that move through a
// list split into pages. It is Chakra UI's Pagination.
//
// Given the number of items, the page size and the current page, the
// component works out on the server which page numbers to show, with
// ellipses standing for the pages in between. With LinkTo every page is a
// plain link, so paging needs no script. Without it the pages are buttons
// and the browser behaviour pages in place, announcing each change in a
// page-change event and through x-model.
//
//	Pagination(240).PageSize(20).Page(4).LinkTo(func(page int) string {
//		return "/articles?page=" + strconv.Itoa(page)
//	})
package pagination

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
