package shortener

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

// The server accepts web links only, whatever the browser let through.
func TestCheckTarget(t *testing.T) {
	for raw, want := range map[string]Problem{
		"":                          ProblemEmpty,
		"   ":                       ProblemEmpty,
		"javascript:alert(1)":       ProblemNotWeb,
		"ftp://example.com/file":    ProblemNotWeb,
		"https://":                  ProblemNoHostName,
		"https://example.com/a?b=c": NoProblem,
		" http://example.com ":      NoProblem,
	} {
		if _, problem := checkTarget(raw); problem != want {
			t.Errorf("%q: want %q, got %q", raw, want, problem)
		}
	}
}

// Shortening the same link twice gives the same code; following it counts
// a visit.
func TestLinkBook(t *testing.T) {
	book := NewLinkBook()
	now := time.Date(2027, 1, 1, 9, 0, 0, 0, time.UTC)
	first := book.Shorten("https://example.com/one", now)
	again := book.Shorten("https://example.com/one", now.Add(time.Minute))
	second := book.Shorten("https://example.com/two", now.Add(time.Hour))
	if first.Code != "1000" || again.Code != first.Code || second.Code != "1001" {
		t.Fatalf("want codes 1000, 1000, 1001; got %s, %s, %s", first.Code, again.Code, second.Code)
	}
	if target, found := book.Follow(first.Code); !found || target != first.Target {
		t.Errorf("follow %s: got %q, %v", first.Code, target, found)
	}
	if _, found := book.Follow("zzzz"); found {
		t.Error("follow zzzz: want not found")
	}
	recent := book.Recent(5)
	if len(recent) != 2 || recent[0].Code != second.Code || recent[1].Visits != 1 {
		t.Errorf("recent: want two, newest first, with one visit to the first; got %+v", recent)
	}
}

// post sends the form with target, as a browser would.
func post(target string) *http.Request {
	form := url.Values{targetField: {target}}
	request := httptest.NewRequest(http.MethodPost, string(homePath), strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return request
}

// The form shortens a good link, and keeps a bad one with its problem.
func TestReadSubmission(t *testing.T) {
	links = NewLinkBook()
	made := readSubmission(post("https://example.com/long"), time.Now())
	if !made.Sent || made.Problem != NoProblem || made.Link.Code == "" {
		t.Errorf("good link: got %+v", made)
	}
	refused := readSubmission(post("javascript:alert(1)"), time.Now())
	if refused.Problem != ProblemNotWeb || refused.Target != "javascript:alert(1)" {
		t.Errorf("bad link: got %+v", refused)
	}
	if looked := readSubmission(httptest.NewRequest(http.MethodGet, "/", nil), time.Now()); looked.Sent {
		t.Errorf("GET: want nothing sent, got %+v", looked)
	}
	markup := Render(shortenForm(refused))
	if !strings.Contains(markup, string(ProblemNotWeb)) {
		t.Errorf("form: want the problem in %s", markup)
	}
}

// The short link's whole address uses the host the reader came by.
func TestShareableAddress(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "http://snip.example/", nil)
	if got := shareableAddress(request, "1000"); got != "http://snip.example/s/1000" {
		t.Errorf("got %q", got)
	}
	request.Header.Set("X-Forwarded-Proto", "https")
	if got := shareableAddress(request, "1000"); got != "https://snip.example/s/1000" {
		t.Errorf("behind a proxy: got %q", got)
	}
}
