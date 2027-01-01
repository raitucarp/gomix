package contacts

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// Searching ignores case and looks in every field; the result is sorted.
func TestSearch(t *testing.T) {
	started := startingBook()
	if found := started.Search("TANAKA"); len(found) != 3 {
		t.Errorf("surname: want 3, got %d", len(found))
	}
	if found := started.Search("7946 1037"); len(found) != 1 || found[0].Name != "Bruno Lindqvist" {
		t.Errorf("phone: got %+v", found)
	}
	all := started.Search("")
	if len(all) != 30 || all[0].Name != "Aiko Kowalski" {
		t.Errorf("all: want 30 sorted by name, got %d starting %q", len(all), all[0].Name)
	}
}

// A page is kept within the pages there are.
func TestPageOf(t *testing.T) {
	all := startingBook().Search("")
	if shown, page := pageOf(all, 0); page != 1 || len(shown) != pageSize {
		t.Errorf("page 0: got page %d with %d", page, len(shown))
	}
	if shown, page := pageOf(all, 99); page != 4 || len(shown) != 30-3*pageSize {
		t.Errorf("page 99: got page %d with %d", page, len(shown))
	}
	if shown, page := pageOf(nil, 3); page != 1 || len(shown) != 0 {
		t.Errorf("empty: got page %d with %d", page, len(shown))
	}
}

// post sends a form with values.
func post(values url.Values) *http.Request {
	request := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(values.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return request
}

// A good draft adds a contact with a toast; a bad one comes back with its
// problems; a delete removes the contact.
func TestApplyChange(t *testing.T) {
	book = &AddressBook{}
	added := applyChange(post(url.Values{nameField: {" Ada Byron "}, emailField: {"ada@example.com"}, phoneField: {"+44 1"}}))
	if added.Toast == nil || !added.Draft.Valid() || len(book.Search("")) != 1 {
		t.Errorf("add: got %+v", added)
	}
	refused := applyChange(post(url.Values{nameField: {""}, emailField: {"ada"}, phoneField: {"call me"}}))
	if refused.Toast != nil || refused.Draft.NameProblem == "" || refused.Draft.EmailProblem == "" || refused.Draft.PhoneProblem == "" {
		t.Errorf("refuse: got %+v", refused)
	}
	deleted := applyChange(post(url.Values{deleteField: {"1"}}))
	if deleted.Toast == nil || len(book.Search("")) != 0 {
		t.Errorf("delete: got %+v", deleted)
	}
}

// The results link every page with the search kept, and the search field
// asks the fragment as it changes.
func TestMarkup(t *testing.T) {
	results := strings.ReplaceAll(Render(SampleResults()), `"`, "")
	for _, want := range []string{"id=results", "href=/?page=1&amp;q=a", "aria-current=page", "Showing 9–16 of"} {
		if !strings.Contains(results, want) {
			t.Errorf("results: want %q in %s", want, results)
		}
	}
	search := strings.ReplaceAll(Render(SearchForm("an")), `"`, "")
	for _, want := range []string{"hx-get=/fragments/results", "input changed delay:300ms", "hx-target=#results", "value=an"} {
		if !strings.Contains(search, want) {
			t.Errorf("search: want %q in %s", want, search)
		}
	}
}
