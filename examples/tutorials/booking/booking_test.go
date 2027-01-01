package booking

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"
)

// Many people booking at once never get more seats than there are.
func TestBookingAtOnceNeverOversells(t *testing.T) {
	office := NewBoxOffice([]Event{{Slug: "gig", Seats: 80, Starts: time.Now()}})
	var wait sync.WaitGroup
	var mutex sync.Mutex
	booked, refused := 0, 0
	for range 200 {
		wait.Go(func() {
			_, err := office.Book("gig", Draft{Tier: standardTier, Seats: 1})
			mutex.Lock()
			defer mutex.Unlock()
			if err == nil {
				booked++
			} else if errors.Is(err, errNotEnough) {
				refused++
			}
		})
	}
	wait.Wait()
	if booked != 80 || refused != 120 || office.SeatsLeft("gig") != 0 {
		t.Errorf("booked %d, refused %d, %d left", booked, refused, office.SeatsLeft("gig"))
	}
}

// Cancelling gives the seats back once; references are unique.
func TestCancelGivesSeatsBackOnce(t *testing.T) {
	office := NewBoxOffice([]Event{{Slug: "gig", Seats: 10}})
	first, _ := office.Book("gig", Draft{Tier: standardTier, Seats: 4})
	second, _ := office.Book("gig", Draft{Tier: standardTier, Seats: 4})
	if first.Reference == second.Reference || len(first.Reference) != referenceLength {
		t.Errorf("references %q and %q", first.Reference, second.Reference)
	}
	office.Cancel(first.Reference)
	office.Cancel(first.Reference)
	if left := office.SeatsLeft("gig"); left != 6 {
		t.Errorf("want 6 left, got %d", left)
	}
	if _, err := office.Book("gig", Draft{Tier: standardTier, Seats: 7}); !errors.Is(err, errNotEnough) {
		t.Errorf("want not enough, got %v", err)
	}
}

// The form is checked on the server.
func TestReadDraft(t *testing.T) {
	post := func(values url.Values) *http.Request {
		request := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(values.Encode()))
		request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		return request
	}
	good := readDraft(post(url.Values{tierField: {"concession"}, seatsField: {"2"}, nameField: {"Ada"}, emailField: {"ada@example.com"}}))
	if !good.Valid() || good.Tier != concessionTier || good.Seats != 2 {
		t.Errorf("good: %+v", good)
	}
	bad := readDraft(post(url.Values{tierField: {"vip"}, seatsField: {"7"}, nameField: {" "}, emailField: {"ada"}}))
	if bad.TierProblem == "" || bad.SeatsProblem == "" || bad.NameProblem == "" || bad.EmailProblem == "" {
		t.Errorf("bad: %+v", bad)
	}
}

// The seats poll themselves, and the ticket carries the reference's code.
func TestMarkup(t *testing.T) {
	card := strings.ReplaceAll(Render(SampleEventCard()), `"`, "")
	for _, want := range []string{"hx-get=/fragments/events/night-sky/seats", "hx-trigger=every 5s", "14 of 60 seats left", "href=/events/night-sky/"} {
		if !strings.Contains(card, want) {
			t.Errorf("card: want %q in %s", want, card)
		}
	}
	ticket := strings.ReplaceAll(Render(SampleTicket()), `"`, "")
	for _, want := range []string{"K7QM2XWA", "£24.00", "2 × Concession", "<svg"} {
		if !strings.Contains(ticket, want) {
			t.Errorf("ticket: want %q in %s", want, ticket)
		}
	}
}
