package generatedname

import "strings"

// PageNumbering numbers the names of one page as it renders, in the order
// they come in it, so a page reads the same whatever rendered before it
// or renders at the same time. The names the program declared before the
// page started rendering, such as those of package variables, keep the
// number they were declared with, led by a zero, as in every page and
// fragment: the page may share them with a fragment, a message or another
// page, and a page's own numbers never start with a zero. A PageNumbering
// belongs to one render; it is not safe for concurrent use.
type PageNumbering struct {
	// since is the last name declared before the page started rendering.
	since int64
	// numbers are the page's numbers for its own names, by the number
	// each was declared with.
	numbers map[int64]int64
}

// StartPage starts numbering a page, before it builds the components
// that declare its names.
func StartPage() *PageNumbering {
	return &PageNumbering{since: declared.Load(), numbers: map[int64]int64{}}
}

// StartDocument starts numbering markup that stands alone, such as an
// email, or one checked in a test: every name in it takes a number of
// its own, in the order it comes, whenever it was declared.
func StartDocument() *PageNumbering {
	return &PageNumbering{numbers: map[int64]int64{}}
}

// Rewrite returns text with every name in it numbered. Give it each text
// of the page that holds names in the order the page writes them, its
// stylesheets, scripts and markup, before anything hashes them: a name
// keeps the number it is first given in all of them.
func (numbering *PageNumbering) Rewrite(text string) string {
	return rewrite(text, numbering.write)
}

// write writes the page's number for the name declared with number.
func (numbering *PageNumbering) write(result *strings.Builder, number int64) {
	if number <= numbering.since {
		writeLasting(result, number)
		return
	}
	numbered, found := numbering.numbers[number]
	if !found {
		numbered = int64(len(numbering.numbers) + 1)
		numbering.numbers[number] = numbered
	}
	writeNumber(result, numbered)
}
