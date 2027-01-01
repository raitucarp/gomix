package tutorial

func init() {
	Register(DocumentationPage{
		Section: Tutorials,
		Order:   25,
		Slug:    "chat",
		Title:   "Build a chat",
		Summary: "A support chat: htmx sends each message, and the answer is written word by word.",
		Icon:    func() IsComponent { return LuMessagesSquare() },
		Content: chatTutorial,
	})
}

func chatTutorial() IsComponent {
	return Content(
		Headline("Build a chat"),
		Lead("Northwind's support chat answers questions about orders, delivery and returns. The server renders the conversation; htmx sends each message and adds it to the log; the assistant shows that it is typing, then writes its answer word by word."),
		Paragraph("The finished code is the module examples/tutorials/chat, a library package at the module root and a program in cmd/chat, like the other tutorials. Its doc.go includes the htmx addon, so Htmx, HtmxAddon and htmx's constants are among the aliases."),
		CodeListing(SourceFile(ChatSource, "doc.go")),

		Subheading("1. Messages"),
		Paragraph("A message knows who wrote it, its text and when it was sent. The visitor's messages arrive whole. The assistant's are written at ten words a second from the time they are sent, so writtenBy works out how much of one is written at any moment, and whether it is finished."),
		CodeListing(SourceExcerpt(ChatSource, "message.go", "sender")),
		CodeListing(SourceExcerpt(ChatSource, "message.go", "message.writtenBy")),

		Subheading("2. The conversation"),
		Paragraph("The example keeps one conversation in memory, guarded by a mutex because every request runs on its own goroutine. A real app keeps one per visitor, in a database."),
		CodeListing(SourceExcerpt(ChatSource, "conversation.go", "support")),
		CodeListing(SourceExcerpt(ChatSource, "conversation.go", "conversation.add")),

		Subheading("3. Answers"),
		Paragraph("The assistant looks for a keyword among the question's words. Swap answerTo for a call to a language model or a help desk, and nothing else changes."),
		CodeListing(SourceExcerpt(ChatSource, "answers.go", "answerTo")),

		Subheading("4. A message on the page"),
		Paragraph("ChatMessage takes its parts in any order and places them: the avatar beside it, the author and time above it, the content in a bubble, the delivery status below it. Outgoing marks the visitor's own messages, which sit at the end of the log in the palette's colour."),
		Paragraph("An answer still being written is marked Streaming, which shows a caret and tells assistive technology to wait for the finished message. Htmx makes it ask the server for the rest of itself every 150 milliseconds and swap itself out; the finished answer has no htmx attributes, so the asking stops."),
		CodeListing(SourceExcerpt(ChatSource, "message_view.go", "messageView")),

		Subheading("5. The page"),
		Paragraph("Chat stacks a header, a log and a composer. The log is a live region, so a screen reader reads each new message, and it stays scrolled to the newest message while the reader is there. Htmx posts the composer's form and adds what the server answers to the end of the log; the composer sends on Enter and empties itself once the message is sent."),
		CodeListing(SourceExcerpt(ChatSource, "support_page.go", "supportPage")),
		CodeListing(SourceFile(ChatSource, "style.go")),

		Subheading("6. Fragments"),
		Paragraph("Sending a message returns two things for the end of the log: the visitor's message, and a typing indicator. The indicator asks for the answer once the assistant has had time to think, and the answer takes its place."),
		CodeListing(SourceExcerpt(ChatSource, "fragments.go", "sendFragment")),
		Paragraph("The answer's address is a route, so the identifier in it is read back as an int, and a link to a missing answer cannot be written by mistake."),
		CodeListing(SourceExcerpt(ChatSource, "fragments.go", "AnswerRoute")),
		CodeListing(SourceExcerpt(ChatSource, "fragments.go", "answerFragment")),

		Subheading("7. Run it"),
		CodeListing(SourceFile(ChatSource, "routes.go")),
		CodeListing(SourceFile(ChatSource, "cmd/chat/main.go")),
		CodeListing(chatRunCommands),
		Paragraph("The chat needs its server: every message and answer is a request to it, so it has no static build."),
	)
}
