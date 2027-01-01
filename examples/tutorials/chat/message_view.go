package chat

import (
	"github.com/raitucarp/gomix/element"
	"strconv"
	"time"
)

// assistantName is the name the assistant signs with.
const assistantName = "Northwind"

// pollInterval is how often a message being written asks the server for
// more of itself.
const pollInterval = 150 * time.Millisecond

// assistantAvatar is the assistant's picture.
func assistantAvatar() IsComponent {
	return Avatar(assistantName).SizeSmall()
}

// messageView shows message as it is written at now. The visitor's own
// messages sit at the end of the log. An answer still being written asks
// the server for the rest every pollInterval, replacing itself each time
// until it is finished.
func messageView(message message, now time.Time) IsComponent {
	text, finished := message.writtenBy(now)
	if message.from == visitor {
		return ChatMessage(
			ChatMessageTime(message.sentAt),
			ChatMessageContent(Text(text)),
			ChatMessageStatus(ChatStatusSent),
		).Outgoing()
	}

	answer := ChatMessage(
		ChatMessageAvatar(assistantAvatar()),
		ChatMessageAuthor(Text(assistantName)),
		ChatMessageTime(message.sentAt),
		ChatMessageContent(Text(text)),
	).Id(element.ElementIdentifier("message-" + strconv.Itoa(message.id)))
	if finished {
		return answer
	}
	return Htmx(answer.Streaming()).
		Get(AnswerRoute.Href(AnswerAddress{Message: message.id})).
		TriggerWith(HtmxEvery(pollInterval)).
		Swap(HtmxSwapOuterHTML)
}
