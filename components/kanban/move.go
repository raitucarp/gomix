package kanban

import (
	"net/http"
	"strconv"
)

// The names a move is posted under.
const (
	fieldCard     = "card"
	fieldColumn   = "column"
	fieldPosition = "position"
)

// AtTheEnd is the Position of a move that puts the card after the others,
// as the form of a page without JavaScript does.
const AtTheEnd = -1

// Move is a card's move, as the board posts it.
type Move struct {
	// Card and Column are the identifiers the card and its new column
	// were rendered with.
	Card   string
	Column string
	// Position is the card's place in the column, counting from zero, or
	// AtTheEnd.
	Position int
}

// ReadMove reads the move a board posted, and reports whether the request
// holds one.
func ReadMove(request *http.Request) (Move, bool) {
	move := Move{
		Card:     request.PostFormValue(fieldCard),
		Column:   request.PostFormValue(fieldColumn),
		Position: AtTheEnd,
	}
	if position, err := strconv.Atoi(request.PostFormValue(fieldPosition)); err == nil && position >= 0 {
		move.Position = position
	}
	return move, move.Card != "" && move.Column != ""
}
