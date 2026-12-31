package shortener

import (
	"slices"
	"strconv"
	"sync"
	"time"
)

// LinkBook keeps the short links, by code and by target, so shortening the
// same link twice gives the same code. A mutex guards it, since many
// requests use it at once. It keeps the links in memory; a real shortener
// would keep them in a database.
type LinkBook struct {
	mutex    sync.Mutex
	byCode   map[string]*ShortLink
	byTarget map[string]*ShortLink
	issued   int
}

// NewLinkBook returns an empty book.
func NewLinkBook() *LinkBook {
	return &LinkBook{byCode: map[string]*ShortLink{}, byTarget: map[string]*ShortLink{}}
}

// firstCode makes the first code four characters long: 36 to the power of
// three, written in base 36, is 1000.
const firstCode = 36 * 36 * 36

// Shorten returns the short link for target, making one if there is none.
// Codes count up in base 36, the digits and the letters a to z, so they
// stay short: four characters cover over a million links.
func (book *LinkBook) Shorten(target string, now time.Time) ShortLink {
	book.mutex.Lock()
	defer book.mutex.Unlock()
	if link, found := book.byTarget[target]; found {
		return *link
	}
	link := &ShortLink{Code: strconv.FormatInt(int64(firstCode+book.issued), 36), Target: target, Created: now}
	book.issued++
	book.byCode[link.Code] = link
	book.byTarget[target] = link
	return *link
}

// Follow counts a visit to the short link with code and returns where it
// leads. found is false for a code that was never issued.
func (book *LinkBook) Follow(code string) (target string, found bool) {
	book.mutex.Lock()
	defer book.mutex.Unlock()
	link, found := book.byCode[code]
	if !found {
		return "", false
	}
	link.Visits++
	return link.Target, true
}

// Recent returns up to count links, newest first.
func (book *LinkBook) Recent(count int) []ShortLink {
	book.mutex.Lock()
	defer book.mutex.Unlock()
	links := make([]ShortLink, 0, len(book.byCode))
	for _, link := range book.byCode {
		links = append(links, *link)
	}
	slices.SortFunc(links, func(first, second ShortLink) int {
		return second.Created.Compare(first.Created)
	})
	return links[:min(count, len(links))]
}

// links is the shortener's one book.
var links = NewLinkBook()
