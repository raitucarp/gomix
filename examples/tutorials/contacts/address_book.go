package contacts

import (
	"slices"
	"strings"
	"sync"
)

// AddressBook keeps the contacts in memory, behind a mutex.
type AddressBook struct {
	mutex    sync.Mutex
	contacts []Contact
	next     int
}

// Add puts a contact in the book with the next number.
func (book *AddressBook) Add(contact Contact) Contact {
	book.mutex.Lock()
	defer book.mutex.Unlock()
	book.next++
	contact.Number = book.next
	book.contacts = append(book.contacts, contact)
	return contact
}

// Remove takes the numbered contact out of the book, and gives it back
// when the book had it.
func (book *AddressBook) Remove(number int) (Contact, bool) {
	book.mutex.Lock()
	defer book.mutex.Unlock()
	index := slices.IndexFunc(book.contacts, func(contact Contact) bool { return contact.Number == number })
	if index < 0 {
		return Contact{}, false
	}
	removed := book.contacts[index]
	book.contacts = slices.Delete(book.contacts, index, index+1)
	return removed, true
}

// Search is every contact matching query, or every contact for an empty
// query, in the order of their names.
func (book *AddressBook) Search(query string) []Contact {
	book.mutex.Lock()
	defer book.mutex.Unlock()
	var found []Contact
	for _, contact := range book.contacts {
		if contact.Matches(query) {
			found = append(found, contact)
		}
	}
	slices.SortFunc(found, func(first, second Contact) int {
		return strings.Compare(strings.ToLower(first.Name), strings.ToLower(second.Name))
	})
	return found
}

// book is the app's address book, started with some neighbours.
var book = startingBook()
