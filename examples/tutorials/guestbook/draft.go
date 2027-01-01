package guestbook

import (
	"strings"
	"time"
	"unicode/utf8"
)

// Draft is what the form sent, and what is wrong with each field. A draft
// with no problems becomes an entry.
type Draft struct {
	Name           string
	Message        string
	NameProblem    string
	MessageProblem string
}

// The longest name and message the guestbook takes.
const (
	longestName    = 60
	longestMessage = 500
)

// openingDay is when the first entry was signed.
var openingDay = time.Date(2027, time.January, 1, 10, 0, 0, 0, time.UTC)

// checkDraft trims the fields and says what is wrong with each. The
// browser checks them too, but the server cannot trust a form, so it
// checks again.
func checkDraft(name string, message string) Draft {
	draft := Draft{Name: strings.TrimSpace(name), Message: strings.TrimSpace(message)}
	switch {
	case draft.Name == "":
		draft.NameProblem = "Tell us your name, or a nickname."
	case utf8.RuneCountInString(draft.Name) > longestName:
		draft.NameProblem = "Keep your name under 60 characters."
	}
	switch {
	case draft.Message == "":
		draft.MessageProblem = "Write a few words for the guestbook."
	case utf8.RuneCountInString(draft.Message) > longestMessage:
		draft.MessageProblem = "Keep your message under 500 characters."
	}
	return draft
}

// Valid reports whether the draft has no problems.
func (draft Draft) Valid() bool {
	return draft.NameProblem == "" && draft.MessageProblem == ""
}
