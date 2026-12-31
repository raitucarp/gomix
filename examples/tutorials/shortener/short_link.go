package shortener

import "time"

// ShortLink is a long link and the short code that stands for it, with
// how often the short link has been followed.
type ShortLink struct {
	Code    string
	Target  string
	Created time.Time
	Visits  int
}
