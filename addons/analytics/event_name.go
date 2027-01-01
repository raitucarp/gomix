package analytics

// EventName names something a visitor did that counts, such as signing up
// or downloading a file: a goal in Plausible, an event in Umami and Google
// Analytics. Name your own once as constants:
//
//	const JoinedWaitlist EventName = "joined_waitlist"
//
// Lowercase words joined by underscores suit every provider; Google
// Analytics allows at most 40 characters, starting with a letter.
type EventName string

// Events Google Analytics recommends and reports on by name. Plausible
// and Umami count them as any other event.
const (
	EventSignUp        EventName = "sign_up"
	EventLogin         EventName = "login"
	EventGenerateLead  EventName = "generate_lead"
	EventSearch        EventName = "search"
	EventShare         EventName = "share"
	EventAddToCart     EventName = "add_to_cart"
	EventBeginCheckout EventName = "begin_checkout"
	EventPurchase      EventName = "purchase"
)
