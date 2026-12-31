package poll

// The poll's two addresses: the ballot, and the results the ballot is
// sent to.
const (
	ballotPath  LocationPath = "/"
	resultsPath LocationPath = "/results"
)

// choiceField is the name the ballot's radio cards share, and so the name
// of the value the form sends.
const choiceField = "choice"
