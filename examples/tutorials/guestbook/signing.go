package guestbook

import (
	"net/http"
	"time"
)

// sign reads the form a POST request sent and, if nothing is wrong with
// it, adds it to the guestbook and returns an empty draft for the next
// visitor. Otherwise it returns the draft with its problems, and the
// guestbook is left alone. The page and the fragment both use it, so the
// form behaves the same with script or without.
func sign(request *http.Request, now time.Time) Draft {
	if request.Method != http.MethodPost {
		return Draft{}
	}
	draft := checkDraft(request.PostFormValue(nameField), request.PostFormValue(messageField))
	if !draft.Valid() {
		return draft
	}
	book.Sign(Entry{Name: draft.Name, Message: draft.Message, Signed: now})
	return Draft{}
}
