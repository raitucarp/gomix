package booking

import "time"

// Tier is a kind of ticket, such as a concession, and its price.
type Tier struct {
	Code, Name, Who string
	Price           Pence
}

// The hall's tiers: every event sells both.
var (
	standardTier   = Tier{Code: "standard", Name: "Standard", Who: "Anyone", Price: 1800}
	concessionTier = Tier{Code: "concession", Name: "Concession", Who: "Students, over-65s and carers", Price: 1200}
	tiers          = []Tier{standardTier, concessionTier}
)

// tierCoded is the tier with the code, if there is one.
func tierCoded(code string) (Tier, bool) {
	for _, tier := range tiers {
		if tier.Code == code {
			return tier, true
		}
	}
	return Tier{}, false
}

// Event is something on at the hall: its address, what it is, when it
// starts and how many seats the hall has for it.
type Event struct {
	Slug, Title, Summary string
	Starts               time.Time
	Seats                int
}
