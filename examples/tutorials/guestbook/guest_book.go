package guestbook

import "sync"

// GuestBook keeps the entries, newest first. A mutex guards them, since
// many visitors sign at once. It keeps them in memory; a real guestbook
// would keep them in a database.
type GuestBook struct {
	mutex   sync.Mutex
	entries []Entry
}

// Sign adds entry at the top.
func (book *GuestBook) Sign(entry Entry) {
	book.mutex.Lock()
	defer book.mutex.Unlock()
	book.entries = append([]Entry{entry}, book.entries...)
}

// Entries returns a copy of the entries, newest first, so the caller can
// read them while others sign.
func (book *GuestBook) Entries() []Entry {
	book.mutex.Lock()
	defer book.mutex.Unlock()
	return append([]Entry(nil), book.entries...)
}

// book is the guestbook, with a first entry so the page is not empty.
var book = &GuestBook{entries: []Entry{{
	Name:    "Ada",
	Message: "The room of ship lanterns is wonderful. We stayed until closing.",
	Signed:  openingDay,
}}}
