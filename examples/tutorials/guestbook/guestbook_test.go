package guestbook

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

// post sends the form with name and message, as a browser would.
func post(name string, message string) *http.Request {
	form := url.Values{nameField: {name}, messageField: {message}}
	request := httptest.NewRequest(http.MethodPost, string(signPath), strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return request
}

// The server finds each field's problem and trims what it keeps.
func TestCheckDraft(t *testing.T) {
	if draft := checkDraft("  Grace ", " Lovely. "); !draft.Valid() || draft.Name != "Grace" || draft.Message != "Lovely." {
		t.Errorf("good draft: got %+v", draft)
	}
	if draft := checkDraft(" ", ""); draft.NameProblem == "" || draft.MessageProblem == "" {
		t.Errorf("empty draft: want both problems, got %+v", draft)
	}
	if draft := checkDraft(strings.Repeat("é", longestName+1), "ok"); draft.NameProblem == "" {
		t.Errorf("long name: want a problem, counted in characters")
	}
	if draft := checkDraft(strings.Repeat("é", longestName), "ok"); !draft.Valid() {
		t.Errorf("name of %d characters: want it accepted, got %+v", longestName, draft)
	}
}

// Signing adds a good entry at the top and leaves the book alone for a
// bad one, keeping what was typed.
func TestSign(t *testing.T) {
	book = &GuestBook{}
	now := time.Date(2027, 1, 2, 11, 0, 0, 0, time.UTC)
	if draft := sign(post("Grace", "Lovely lanterns."), now); !draft.Valid() || draft.Name != "" {
		t.Errorf("good entry: want an empty draft back, got %+v", draft)
	}
	if draft := sign(post("Alan", ""), now); draft.Valid() || draft.Name != "Alan" {
		t.Errorf("bad entry: want the draft kept with a problem, got %+v", draft)
	}
	sign(post("Katherine", "Back next year."), now.Add(time.Hour))
	entries := book.Entries()
	if len(entries) != 2 || entries[0].Name != "Katherine" || entries[1].Name != "Grace" {
		t.Errorf("want two entries, newest first, got %+v", entries)
	}
}

// After signing, the fragment answers with the form and the list swapped
// out of band; after a problem, with the form alone.
func TestSignFragment(t *testing.T) {
	book = &GuestBook{}
	signed := strings.ReplaceAll(Render(HtmlFragment(signForm(Draft{}), Htmx(entryList([]Entry{{Name: "Grace", Message: "<b>Hi</b>"}})).SwapOutOfBand())), `"`, "")
	for _, want := range []string{"hx-post=/fragments/sign", "hx-target=this", "hx-swap=outerHTML", "id=entries", "hx-swap-oob=true", "&lt;b&gt;Hi&lt;/b&gt;"} {
		if !strings.Contains(signed, want) {
			t.Errorf("signed: want %q in %s", want, signed)
		}
	}
	refused := Render(signForm(checkDraft("", "")))
	if !strings.Contains(refused, "Tell us your name") || strings.Contains(refused, "hx-swap-oob") {
		t.Errorf("refused: want the problem and no list, got %s", refused)
	}
}
