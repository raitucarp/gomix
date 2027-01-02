package generatedname

import (
	"crypto/sha256"
	"strings"
)

// PageNumbering numbers the names of one page as it renders, in the order
// they come in it, so a page reads the same whatever rendered before it
// or renders at the same time. The page's own names start with letters
// its address gives, then their number. The names the program declared
// before the page started rendering, such as those of package variables,
// keep the number they were declared with, led by a zero, as in every
// page and fragment: the page may share them with a fragment, a message
// or another page. A PageNumbering belongs to one render; it is not safe
// for concurrent use.
type PageNumbering struct {
	// since is the last name declared before the page started rendering.
	since int64
	// letters start the page's own names; see StartPage.
	letters string
	// numbers are the page's numbers for its own names, by the number
	// each was declared with.
	numbers map[int64]int64
}

// StartPage starts numbering the page at address, before it builds the
// components that declare its names. address names the page apart from
// its language. Pages a reader moves between without reloading, as the
// router addon moves, keep their scripts in one window and the frame of
// the first page around the content of the next, so each page's own names
// start with letters of its address: no two pages share a name, while the
// copies of a page in other languages do, and so their stylesheets.
func StartPage(address string) *PageNumbering {
	return &PageNumbering{since: declared.Load(), letters: addressLetters(address), numbers: map[int64]int64{}}
}

// addressLetterCount is how many letters of its address start a page's own
// names: enough that two pages of a site of thousands seldom share them.
const addressLetterCount = 6

// addressLetters are the lower-case letters a hash of address gives.
func addressLetters(address string) string {
	sum := sha256.Sum256([]byte(address))
	letters := make([]byte, addressLetterCount)
	for index := range letters {
		letters[index] = 'a' + sum[index]%26
	}
	return string(letters)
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
	result.WriteString(numbering.letters)
	writeNumber(result, numbered)
}
