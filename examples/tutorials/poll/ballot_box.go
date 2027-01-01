package poll

import "sync"

// BallotBox counts the votes. Many requests can vote at once, so a mutex
// guards the counts. It keeps them in memory: a real poll would keep them
// in a database, and nothing else in the app would change.
type BallotBox struct {
	mutex sync.Mutex
	votes map[Choice]int
}

// Tally is one answer's share of the votes.
type Tally struct {
	Answer Answer
	Votes  int
}

// NewBallotBox returns an empty ballot box.
func NewBallotBox() *BallotBox {
	return &BallotBox{votes: map[Choice]int{}}
}

// Cast counts one vote for choice.
func (box *BallotBox) Cast(choice Choice) {
	box.mutex.Lock()
	defer box.mutex.Unlock()
	box.votes[choice]++
}

// Tallies returns the votes for every answer, in the ballot's order, and
// the number of votes in all.
func (box *BallotBox) Tallies() ([]Tally, int) {
	box.mutex.Lock()
	defer box.mutex.Unlock()
	tallies := make([]Tally, 0, len(answers))
	total := 0
	for _, answer := range answers {
		votes := box.votes[answer.Choice]
		tallies = append(tallies, Tally{Answer: answer, Votes: votes})
		total += votes
	}
	return tallies, total
}

// ballots is the poll's one ballot box.
var ballots = NewBallotBox()
