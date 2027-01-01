package contacts

import (
	"net/http"
	"net/mail"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Draft is a new contact as the form sent it, with a problem for each
// field that has one.
type Draft struct {
	Name, Email, Phone                      string
	NameProblem, EmailProblem, PhoneProblem string
}

// Valid reports whether the draft has no problem.
func (draft Draft) Valid() bool {
	return draft.NameProblem == "" && draft.EmailProblem == "" && draft.PhoneProblem == ""
}

// Contact is the contact the draft makes.
func (draft Draft) Contact() Contact {
	return Contact{Name: draft.Name, Email: draft.Email, Phone: draft.Phone}
}

// longestName is the longest name accepted, in characters.
const longestName = 60

// readDraft trims what the form sent and checks it: a name, an email
// address that parses, and a telephone number of digits, spaces and a
// leading plus, if there is one.
func readDraft(request *http.Request) Draft {
	draft := Draft{
		Name:  strings.TrimSpace(request.FormValue(nameField)),
		Email: strings.TrimSpace(request.FormValue(emailField)),
		Phone: strings.TrimSpace(request.FormValue(phoneField)),
	}
	switch {
	case draft.Name == "":
		draft.NameProblem = "Write their name."
	case utf8.RuneCountInString(draft.Name) > longestName:
		draft.NameProblem = "Keep the name shorter."
	}
	if address, err := mail.ParseAddress(draft.Email); err != nil || address.Address != draft.Email {
		draft.EmailProblem = "Write an email address, such as ada@example.com."
	}
	if !isPhoneNumber(draft.Phone) {
		draft.PhoneProblem = "Use digits and spaces, with a + in front if you like."
	}
	return draft
}

// isPhoneNumber reports whether text is empty or digits and spaces, with a
// plus in front.
func isPhoneNumber(text string) bool {
	for index, character := range text {
		if !unicode.IsDigit(character) && character != ' ' && !(character == '+' && index == 0) {
			return false
		}
	}
	return true
}
