package chat

import "time"

// The log's id, and the selector htmx finds the log by to add messages.
const (
	logIdentifier              = "conversation"
	logSelector   HtmxSelector = "#" + logIdentifier
)

// supportPage shows the conversation so far in a chat that fills the
// window. The composer posts each message with htmx, which adds the
// server's answer to the end of the log.
func supportPage(page *Page) IsComponent {
	now := time.Now()
	var messages []IsComponent
	for _, message := range support.all() {
		messages = append(messages, messageView(message, now))
	}

	composer := Htmx(ChatComposer().Name(messageField).Placeholder("Ask about an order, delivery or returns")).
		Post(string(sendPath)).
		Target(logSelector).
		Swap(HtmxSwapBeforeEnd)

	chat := Chat(
		ChatHeader(assistantAvatar(), Text("Northwind support")),
		ChatLog(messages...).Id(logIdentifier),
		composer,
	).VariantElevated()
	chat.Element().Style(chatStyle...)

	main := Main(chat).Element().Style(pageStyle...)
	SetPalette(main, PaletteTeal)
	return main
}
