package guestbook

import "time"

// Entry is one signature in the guestbook.
type Entry struct {
	Name    string
	Message string
	Signed  time.Time
}
