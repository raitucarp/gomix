package microblog

import (
	"strings"
	"time"
	"unicode/utf8"
)

// Composer writes a post. Through htmx it posts to the publish fragment
// and puts the answer, the new post, at the top of the timeline
// (SwapAfterBegin). The answer also carries a fresh composer out of band,
// which empties the box, or keeps the text with a problem.
func Composer(text string, problem string) IsComponent {
	box := Textarea().Name(textField).Value(text).Placeholder("What's happening nearby?").MaxLength(longestPost).Required().Rows(3)
	form := Form(
		Stack(
			labelledField("New post", problem, box),
			Button(Text("Post"), LuSend()).TypeSubmit().PaletteTeal(),
		).Gap(3).AlignEnd(),
	).Action(publishPath).MethodPost()
	return Box(
		Htmx(form).Post(publishPath).Target(HtmxSelector("#" + timelineAnchor)).Swap(HtmxSwapAfterBegin),
	).Component().Id(composerAnchor)
}

// publishFragment publishes the reader's post: the post for the top of
// the timeline, an empty composer and no note that the timeline is
// empty; or, for a post that is empty or
// too long, nothing for the timeline and the composer with the problem.
func publishFragment(fragment *Fragment) IsComponent {
	request := fragment.Request()
	reader := sessions.Reader(request)
	text := strings.TrimSpace(request.FormValue(textField))
	problem := ""
	switch {
	case reader == "":
		problem = "Sign in to post."
	case text == "":
		problem = "Write something first."
	case utf8.RuneCountInString(text) > longestPost:
		problem = "Keep it to 280 characters."
	}
	if problem != "" {
		return Htmx(Composer(text, problem)).SwapOutOfBand()
	}
	post := feed.Publish(reader, text, time.Now())
	return HtmlFragment(PostCard(post, reader), Htmx(Composer("", "")).SwapOutOfBand(), Htmx(nothingYet(false)).SwapOutOfBand())
}
