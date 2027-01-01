package contacts

import "strings"

// Contact is a person in the address book: a number, which never changes,
// a name, an email address and a telephone number.
type Contact struct {
	Number int
	Name   string
	Email  string
	Phone  string
}

// Matches reports whether the contact's name, email address or telephone
// number holds query, whatever its case.
func (contact Contact) Matches(query string) bool {
	query = strings.ToLower(strings.TrimSpace(query))
	for _, field := range []string{contact.Name, contact.Email, contact.Phone} {
		if strings.Contains(strings.ToLower(field), query) {
			return true
		}
	}
	return false
}
