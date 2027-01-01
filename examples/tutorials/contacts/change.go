package contacts

import (
	"net/http"
	"strconv"
)

// Change is what a post did: the toast that says so, if any, and the
// draft to show in the dialog.
type Change struct {
	Toast *ToastRootComponent
	Draft Draft
}

// applyChange does what a post asks. A delete button names a contact to
// remove; anything else is the dialog's form, adding a contact when it is
// good. Either way a toast says what happened, or the draft comes back
// with its problems.
func applyChange(request *http.Request) Change {
	if request.Method != http.MethodPost {
		return Change{}
	}
	if number, err := strconv.Atoi(request.FormValue(deleteField)); err == nil {
		if removed, found := book.Remove(number); found {
			return Change{Toast: Toast(removed.Name + " was deleted").TypeInfo()}
		}
		return Change{Toast: Toast("That contact was already gone").TypeWarning()}
	}
	draft := readDraft(request)
	if !draft.Valid() {
		return Change{Draft: draft}
	}
	added := book.Add(draft.Contact())
	return Change{Toast: Toast(added.Name + " was added").Description(added.Email).TypeSuccess()}
}
