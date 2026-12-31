// Package chat renders a conversation: a log of messages, each with its
// author, time, content and delivery status, an indicator that someone is
// typing, and a composer to write the next message.
//
// The server renders the conversation as it stands; htmx or a page reload
// adds what comes next. The log is a live region, so assistive technology
// reads each new message as it arrives, and it stays scrolled to the
// newest message while the reader is there.
//
//	Chat(
//		ChatHeader(Avatar("Ana Lima"), Text("Ana Lima")),
//		ChatLog(
//			ChatDayDivider(Text("Today")),
//			ChatMessage(
//				ChatMessageAvatar(Avatar("Ana Lima")),
//				ChatMessageAuthor(Text("Ana Lima")),
//				ChatMessageTime(sentAt),
//				ChatMessageContent(Text("Is the order on its way?")),
//			),
//			ChatMessage(
//				ChatMessageContent(Text("It left the warehouse this morning.")),
//				ChatMessageStatus(ChatStatusRead),
//			).Outgoing(),
//			ChatTypingIndicator("Ana Lima"),
//		),
//		ChatComposer().Name("text"),
//	)
package chat

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph,components/internal/messages,components/button,components/textarea,components/format_date -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
