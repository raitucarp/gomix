package gomix

// sentStyles are the stylesheets a connection has sent the page, by key,
// so each goes to the page once. The connection holds a lock while it
// writes, and over the use of its sentStyles.
type sentStyles map[uint64]bool

// ahead is message's data, led by its styles when they have not been sent,
// and whether they lead it.
func (sent sentStyles) ahead(message encodedMessage) ([]byte, bool) {
	if message.styles == "" || sent[message.stylesKey] {
		return message.data, false
	}
	return append([]byte(message.styles), message.data...), true
}
