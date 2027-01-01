package poll

import (
	"fmt"
	"net/http"
)

// resultsPage counts the vote the ballot sent, if there is one, and shows
// the results.
func resultsPage(page *Page) IsComponent {
	return results(ballots, countVote(page.Request(), page.Response()))
}

// Outcome is what became of a request to the results page.
type Outcome int

const (
	// JustLooking: the reader opened the results without voting.
	JustLooking Outcome = iota
	// Counted: the vote was counted.
	Counted
	// AlreadyVoted: this browser has voted before; the vote was not counted.
	AlreadyVoted
	// NotAnAnswer: the form sent a value the poll does not offer.
	NotAnAnswer
)

// countVote reads the form a POST request sent and casts its vote, once
// per browser. It is apart from the page so a test can call it with a
// request of its own.
func countVote(request *http.Request, response http.ResponseWriter) Outcome {
	if request.Method != http.MethodPost {
		return JustLooking
	}
	answer, found := answerOf(request.PostFormValue(choiceField))
	if !found {
		return NotAnAnswer
	}
	if hasVoted(request) {
		return AlreadyVoted
	}
	ballots.Cast(answer.Choice)
	rememberVoter(response)
	return Counted
}

// results shows a message about the vote, then a bar for each answer in
// box.
func results(box *BallotBox, outcome Outcome) IsComponent {
	tallies, total := box.Tallies()
	bars := make([]IsComponent, 0, len(tallies))
	for _, tally := range tallies {
		bars = append(bars, tallyBar(tally, total))
	}
	return Stack(
		Heading(Text(question)).Size2xl(),
		outcomeAlert(outcome),
		Stack(bars...).Gap(5),
		StyledText(Text(votesInAll(total))).ToneMuted(),
		Link(Text("Back to the ballot")).Href(string(ballotPath)),
	).Gap(6)
}

// outcomeAlert tells the reader what happened to their vote. A reader who
// only came to look gets no message.
func outcomeAlert(outcome Outcome) IsComponent {
	return Match(outcome,
		Case(Counted, Alert(AlertTitle(Text("Thank you, your vote is counted."))).StatusSuccess()),
		Case(AlreadyVoted, Alert(AlertTitle(Text("You have voted already, so this vote was not counted."))).StatusInfo()),
		Case(NotAnAnswer, Alert(AlertTitle(Text("That is not one of the answers. Pick one from the ballot."))).StatusError()),
	)
}

// tallyBar is a labelled bar whose length is the answer's share of the
// votes. Progress is a meter that screen readers announce with its label
// and value.
func tallyBar(tally Tally, total int) IsComponent {
	return Progress(
		ProgressLabel(Text(tally.Answer.Name)),
		ProgressValueText(Text(fmt.Sprintf("%d of %d", tally.Votes, total))),
	).Max(float64(max(total, 1))).Value(float64(tally.Votes)).PaletteTeal()
}

// votesInAll counts the votes in words: one vote, or so many votes.
func votesInAll(total int) string {
	if total == 1 {
		return "1 vote in all."
	}
	return fmt.Sprintf("%d votes in all.", total)
}
