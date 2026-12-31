package poll

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// vote sends the ballot with choice, carrying cookies, as a browser would.
func vote(choice string, cookies ...*http.Cookie) (Outcome, *httptest.ResponseRecorder) {
	form := url.Values{choiceField: {choice}}
	request := httptest.NewRequest(http.MethodPost, string(resultsPath), strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for _, cookie := range cookies {
		request.AddCookie(cookie)
	}
	response := httptest.NewRecorder()
	return countVote(request, response), response
}

// A vote counts once per browser, and only for an answer the poll offers.
func TestCountVote(t *testing.T) {
	ballots = NewBallotBox()

	outcome, response := vote(string(ChoiceKyoto))
	if outcome != Counted {
		t.Fatalf("first vote: want Counted, got %d", outcome)
	}
	cookies := response.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Name != votedCookie || !cookies[0].HttpOnly {
		t.Fatalf("first vote: want an HttpOnly %q cookie, got %v", votedCookie, cookies)
	}

	if outcome, _ := vote(string(ChoiceLisbon), cookies...); outcome != AlreadyVoted {
		t.Errorf("second vote: want AlreadyVoted, got %d", outcome)
	}
	if outcome, _ := vote("atlantis"); outcome != NotAnAnswer {
		t.Errorf("unknown answer: want NotAnAnswer, got %d", outcome)
	}
	looking := httptest.NewRequest(http.MethodGet, string(resultsPath), nil)
	if outcome := countVote(looking, httptest.NewRecorder()); outcome != JustLooking {
		t.Errorf("GET: want JustLooking, got %d", outcome)
	}

	tallies, total := ballots.Tallies()
	if total != 1 {
		t.Fatalf("want 1 vote in all, got %d", total)
	}
	for _, tally := range tallies {
		if want := map[bool]int{true: 1}[tally.Answer.Choice == ChoiceKyoto]; tally.Votes != want {
			t.Errorf("%s: want %d votes, got %d", tally.Answer.Choice, want, tally.Votes)
		}
	}
}

// The results show every answer and tell the voter what became of the
// vote.
func TestResults(t *testing.T) {
	ballots = NewBallotBox()
	ballots.Cast(ChoiceOaxaca)

	markup := Render(results(ballots, Counted))
	for _, want := range []string{"Lisbon", "Kyoto", "Reykjavík", "Oaxaca", "1 of 1", "your vote is counted", "1 vote in all."} {
		if !strings.Contains(markup, want) {
			t.Errorf("results: want %q in %s", want, markup)
		}
	}
	if markup := Render(results(ballots, JustLooking)); strings.Contains(markup, "role=\"alert\"") || strings.Contains(markup, "your vote") {
		t.Errorf("results without a vote: want no message, got %s", markup)
	}
}

// A static build writes the ballot and the results.
func TestStaticBuild(t *testing.T) {
	directory := t.TempDir()
	App(Static(directory), Web(Routes()...))

	ballot, err := os.ReadFile(filepath.Join(directory, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	// The minifier drops the quotes it can, so the page is read without them.
	page := strings.ReplaceAll(string(ballot), `"`, "")
	for _, want := range []string{question, "name=choice", "method=post", "action=/results"} {
		if !strings.Contains(page, want) {
			t.Errorf("ballot: want %q in the page", want)
		}
	}
	if _, err := os.Stat(filepath.Join(directory, "results", "index.html")); err != nil {
		t.Error(err)
	}
}
