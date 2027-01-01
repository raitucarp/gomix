package shortener

import (
	"net/url"
	"strings"
)

// Problem says what is wrong with a link the form sent. Each problem is a
// constant, and its text is the message the reader sees.
type Problem string

const (
	NoProblem         Problem = ""
	ProblemEmpty      Problem = "Paste the link you want to shorten."
	ProblemNotWeb     Problem = "Only web links can be shortened: they start with http:// or https://."
	ProblemNoHostName Problem = "The link has no site in it, such as example.com."
)

// checkTarget reads a link from the form. The browser checks that an
// address input holds an address, but javascript:alert(1) is an address
// too, and a form can be sent without a browser; so the server checks
// again, and accepts only links to web pages.
func checkTarget(raw string) (string, Problem) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", ProblemEmpty
	}
	address, err := url.Parse(raw)
	if err != nil || (address.Scheme != "http" && address.Scheme != "https") {
		return raw, ProblemNotWeb
	}
	if address.Hostname() == "" {
		return raw, ProblemNoHostName
	}
	return address.String(), NoProblem
}
