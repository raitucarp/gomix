package booking

import (
	"net/http"
	"net/mail"
	"strconv"
	"strings"
)

// Draft is a booking as the form sent it: checked, with a problem for
// each field that has one, and what was typed, to show again.
type Draft struct {
	Tier                      Tier
	Seats                     int
	Name, Email               string
	TierCode, SeatsText       string
	TierProblem, SeatsProblem string
	NameProblem, EmailProblem string
}

// Valid reports whether the draft has no problem.
func (draft Draft) Valid() bool {
	return draft.TierProblem == "" && draft.SeatsProblem == "" && draft.NameProblem == "" && draft.EmailProblem == ""
}

// blankDraft is the form before anything is typed: one standard seat.
func blankDraft() Draft {
	return Draft{Tier: standardTier, Seats: 1, TierCode: standardTier.Code, SeatsText: "1"}
}

// readDraft checks what the form sent: a tier the hall sells, one to six
// seats, a name and an email address to send the ticket to.
func readDraft(request *http.Request) Draft {
	draft := Draft{
		TierCode:  request.FormValue(tierField),
		SeatsText: strings.TrimSpace(request.FormValue(seatsField)),
		Name:      strings.TrimSpace(request.FormValue(nameField)),
		Email:     strings.TrimSpace(request.FormValue(emailField)),
	}
	tier, found := tierCoded(draft.TierCode)
	if !found {
		draft.TierProblem = "Choose a kind of ticket."
	}
	draft.Tier = tier
	seats, err := strconv.Atoi(draft.SeatsText)
	if err != nil || seats < 1 || seats > mostSeats {
		draft.SeatsProblem = "Book from 1 to " + strconv.Itoa(mostSeats) + " seats."
	}
	draft.Seats = seats
	if draft.Name == "" {
		draft.NameProblem = "Write the name the booking is under."
	}
	if address, err := mail.ParseAddress(draft.Email); err != nil || address.Address != draft.Email {
		draft.EmailProblem = "Write an email address, such as ada@example.com."
	}
	return draft
}
