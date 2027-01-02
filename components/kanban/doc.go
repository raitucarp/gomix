// Package kanban renders a kanban board: columns of cards that move by
// dragging or by keyboard, each move saved on the server.
//
// A card is focusable. Space or Enter picks it up, the arrow keys move it
// within its column and to the columns beside it, and Space or Enter
// drops it, or Escape puts it back; the board's live region says each
// step, and its instructions describe every card. A drop posts the card,
// its column and its place to the board's address, through htmx when it
// is on the page. Without JavaScript each card has a small form that
// posts the same fields.
//
//	kanban.Root(
//		kanban.Column("todo", "To do",
//			kanban.Card("42", "Fix the login page", element.Text("Reported twice")),
//		),
//		kanban.Column("done", "Done"),
//	).SaveTo("/board/moves").Label("Sprint")
//
// The route reads the move with ReadMove, keeps it, and answers htmx with
// no content or a browser with a redirect back to the board:
//
//	move, ok := kanban.ReadMove(request)
package kanban

//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
