package microblog

import (
	"net/http"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// AccountDraft is a sign-up or sign-in form as it was sent, with a
// problem for each field that has one. The password is never sent back.
type AccountDraft struct {
	Handle, Name, password              string
	HandleProblem, NameProblem, Problem string
}

// readSignUp checks a new account: a handle of small letters and digits,
// a name, and a password long enough to resist guessing.
func readSignUp(request *http.Request) AccountDraft {
	draft := AccountDraft{
		Handle:   strings.ToLower(strings.TrimSpace(request.FormValue(handleField))),
		Name:     strings.TrimSpace(request.FormValue(nameField)),
		password: request.FormValue(passwordField),
	}
	if draft.Handle == "" || strings.IndexFunc(draft.Handle, notHandleCharacter) >= 0 || len(draft.Handle) > 20 {
		draft.HandleProblem = "Use up to 20 small letters and digits."
	}
	if draft.Name == "" {
		draft.NameProblem = "Write the name you go by."
	}
	if utf8.RuneCountInString(draft.password) < shortestPassword {
		draft.Problem = "Use a password of at least " + strconv.Itoa(shortestPassword) + " characters."
	}
	return draft
}

// notHandleCharacter reports whether a character cannot be in a handle.
func notHandleCharacter(character rune) bool {
	return !(character >= 'a' && character <= 'z' || unicode.IsDigit(character) && character < unicode.MaxASCII)
}

// Valid reports whether the draft has no problem.
func (draft AccountDraft) Valid() bool {
	return draft.HandleProblem == "" && draft.NameProblem == "" && draft.Problem == ""
}
