package shortener

import (
	"net/http"
	"time"
)

// Submission is what the form sent and what became of it: the link as the
// reader typed it, the short link made from it, or the problem with it.
type Submission struct {
	Sent    bool
	Target  string
	Link    ShortLink
	Problem Problem
}

// readSubmission shortens the link a POST request sent. A GET request
// sent nothing, and gets an empty submission.
func readSubmission(request *http.Request, now time.Time) Submission {
	if request.Method != http.MethodPost {
		return Submission{}
	}
	target, problem := checkTarget(request.PostFormValue(targetField))
	if problem != NoProblem {
		return Submission{Sent: true, Target: target, Problem: problem}
	}
	return Submission{Sent: true, Target: target, Link: links.Shorten(target, now)}
}

// homePage is the form, the new short link when there is one, and the
// recent links.
func homePage(page *Page) IsComponent {
	request := page.Request()
	submission := readSubmission(request, time.Now())
	made := submission.Sent && submission.Problem == NoProblem
	return Stack(
		Heading(Text("Make a long link short")).Size2xl(),
		shortenForm(submission),
		When(made, func() IsComponent {
			return resultCard(shareableAddress(request, submission.Link.Code), submission.Link)
		}),
		Heading(Text("Recent links")).SizeLarge(),
		recentLinks(links.Recent(5)),
	).Gap(6)
}
