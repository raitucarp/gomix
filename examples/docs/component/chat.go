package component

import "time"

func init() {
	Register(ComponentPage{
		Name:        "Chat",
		Summary:     "A conversation: messages with their author, time and status, a typing indicator and a composer.",
		AlsoKnownAs: []string{"Messenger", "Conversation", "Message list", "Chat bubble", "Prompt input"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicChat),
			Demonstrate("Bubble and plain", chatMessageVariants),
			Demonstrate("Sizes", chatMessageSizes),
			Demonstrate("Delivery status", chatDeliveryStatus),
			Demonstrate("Messages in a row", chatMessageGroup),
			Demonstrate("Streaming an answer", chatStreaming),
			Demonstrate("Typing indicator", chatTypingIndicator),
			Demonstrate("Composer with actions", chatComposerWithActions),
			Demonstrate("Palette", chatPalette),
		},
		Parts: []AnatomyPart{
			Anatomy("Chat", "section", "The frame: a header, a log and a composer, stacked to fill its height."),
			Anatomy("ChatHeader", "header", "The bar at the top, such as the other person's avatar and name."),
			Anatomy("ChatLog", "div", "The scrolling list of messages: a live region named \"Conversation\"."),
			Anatomy("ChatDayDivider", "div", "A line across the log where a new day starts, with its date."),
			Anatomy("ChatMessage", "article", "One message, or several in a row from one author; Outgoing marks the reader's own."),
			Anatomy("ChatMessageAvatar", "div", "The author's picture beside the message, hidden from assistive technology."),
			Anatomy("ChatMessageAuthor", "span", "The author's name above the message."),
			Anatomy("ChatMessageTime", "time", "When the message was sent, with the instant in its datetime attribute."),
			Anatomy("ChatMessageContent", "div", "What the message says: a bubble in the bubble look."),
			Anatomy("ChatMessageStatus", "span", "Sending, sent, delivered, read or not sent: an icon and its name."),
			Anatomy("ChatMessageGroup", "div", "Messages in a row from one author, under one avatar and name."),
			Anatomy("ChatTypingIndicator", "div", "Three bouncing dots, and who is typing for assistive technology."),
			Anatomy("ChatComposer", "form", "A field that grows with its text and a send button."),
			Anatomy("ChatComposerActions", "div", "Buttons before the field, such as one to attach a file."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Enter", "Sends the message written in the composer."),
			Keystroke("Shift + Enter", "Starts a new line in the composer."),
			Keystroke("Tab", "Moves to the log, then to the composer's field and its send button."),
			Keystroke("Arrow up / Arrow down", "Scroll the log once it has focus."),
		},
		Accessibility: []string{
			"The log has role=\"log\", a polite live region: assistive technology reads each message added to it, without interrupting.",
			"The log can be focused, so a keyboard can scroll it, and it is named \"Conversation\" in the page's language.",
			"Each message is an article, so a screen reader can move from message to message.",
			"A message being written is aria-busy, so its text is read once it is finished, not word by word.",
			"The delivery status is an icon with its name, such as \"Read\", for assistive technology, so it is not shown by colour or shape alone.",
			"The typing indicator is a status region that says who is typing; its dots are hidden from assistive technology, and they fade rather than bounce for readers who ask for reduced motion.",
			"The composer's field and send button are named \"Message\" and \"Send message\" in the page's language.",
		},
	})
}

// chatMorning is when the example conversations take place.
var chatMorning = time.Date(2027, time.January, 1, 9, 41, 0, 0, time.UTC)

func basicChat() IsComponent {
	return Chat(
		ChatHeader(Avatar("Ana Lima").SizeSmall().PaletteFromName().Status(AvatarStatusOnline), Text("Ana Lima")),
		ChatLog(
			ChatDayDivider(Text("Today")),
			ChatMessage(
				ChatMessageAvatar(Avatar("Ana Lima").SizeSmall().PaletteFromName()),
				ChatMessageAuthor(Text("Ana Lima")),
				ChatMessageTime(chatMorning),
				ChatMessageContent(Text("Hi! Is my order on its way?")),
			),
			ChatMessage(
				ChatMessageTime(chatMorning.Add(2*time.Minute)),
				ChatMessageContent(Text("It left the warehouse this morning and arrives tomorrow.")),
				ChatMessageStatus(ChatStatusRead),
			).Outgoing(),
			ChatTypingIndicator("Ana Lima").Avatar(Avatar("Ana Lima").SizeSmall().PaletteFromName()),
		),
		ChatComposer().Placeholder("Write a message").Action("/messages"),
	).Component().H(112).MaxW(128)
}

func chatMessageVariants() IsComponent {
	return SimpleGrid(
		ChatLog(ChatExchangeSample(ChatBubble)...),
		ChatLog(ChatExchangeSample(ChatPlain)...),
	).Columns(2).Gap(6)
}

// ChatExchangeSample is a question and its answer, in the look variant.
func ChatExchangeSample(variant ChatMessageVariant) []IsComponent {
	return []IsComponent{
		ChatMessage(
			ChatMessageAvatar(Avatar("Ana Lima").SizeSmall().PaletteFromName()),
			ChatMessageAuthor(Text("Ana Lima")),
			ChatMessageContent(Text("Can I change the delivery address?")),
		).Variant(variant),
		ChatMessage(
			ChatMessageAvatar(Avatar("Support").SizeSmall()),
			ChatMessageAuthor(Text("Support")),
			ChatMessageContent(Text("Yes, until the parcel leaves the warehouse.")),
		).Variant(variant).Outgoing(),
	}
}

func chatMessageSizes() IsComponent {
	return ChatLog(
		ChatMessage(ChatMessageContent(Text("Small"))).SizeSmall(),
		ChatMessage(ChatMessageContent(Text("Medium"))).SizeMedium(),
		ChatMessage(ChatMessageContent(Text("Large"))).SizeLarge(),
	)
}

func chatDeliveryStatus() IsComponent {
	return ChatLog(
		ChatMessage(ChatMessageContent(Text("Sending")), ChatMessageStatus(ChatStatusSending)).Outgoing(),
		ChatMessage(ChatMessageContent(Text("Sent")), ChatMessageStatus(ChatStatusSent)).Outgoing(),
		ChatMessage(ChatMessageContent(Text("Delivered")), ChatMessageStatus(ChatStatusDelivered)).Outgoing(),
		ChatMessage(ChatMessageContent(Text("Read")), ChatMessageStatus(ChatStatusRead)).Outgoing(),
		ChatMessage(ChatMessageContent(Text("Not sent")), ChatMessageStatus(ChatStatusFailed)).Outgoing(),
	)
}

func chatMessageGroup() IsComponent {
	return ChatLog(
		ChatMessageGroup(
			ChatMessage(
				ChatMessageAvatar(Avatar("Ana Lima").SizeSmall().PaletteFromName()),
				ChatMessageAuthor(Text("Ana Lima")),
				ChatMessageTime(chatMorning),
				ChatMessageContent(Text("Good morning!")),
			),
			ChatMessage(
				ChatMessageAvatar(Avatar("Ana Lima").SizeSmall().PaletteFromName()),
				ChatMessageAuthor(Text("Ana Lima")),
				ChatMessageTime(chatMorning),
				ChatMessageContent(Text("The parcel came a day early.")),
			),
			ChatMessage(
				ChatMessageAvatar(Avatar("Ana Lima").SizeSmall().PaletteFromName()),
				ChatMessageAuthor(Text("Ana Lima")),
				ChatMessageTime(chatMorning.Add(time.Minute)),
				ChatMessageContent(Text("Thank you!")),
			),
		),
	)
}

func chatStreaming() IsComponent {
	return ChatLog(
		ChatMessage(
			ChatMessageAuthor(Text("You")),
			ChatMessageContent(Text("How do I give a chat a height?")),
		).VariantPlain().Outgoing(),
		ChatMessage(
			ChatMessageAuthor(Text("Assistant")),
			ChatMessageContent(Text("Give the chat a height of its own, or place it in")),
		).VariantPlain().Streaming(),
	)
}

func chatTypingIndicator() IsComponent {
	return ChatLog(
		ChatTypingIndicator("Ana Lima"),
		ChatTypingIndicator("Ana Lima").Avatar(Avatar("Ana Lima").SizeSmall().PaletteFromName()).ShowLabel(),
	)
}

func chatComposerWithActions() IsComponent {
	return ChatComposer(
		ChatComposerActions(IconButton("Attach a file", LuPaperclip()).VariantGhost()),
	).Placeholder("Write a message").Action("/messages")
}

func chatPalette() IsComponent {
	return ChatLog(
		ChatMessage(ChatMessageContent(Text("Teal")), ChatMessageStatus(ChatStatusRead)).Outgoing().Palette(PaletteTeal),
		ChatMessage(ChatMessageContent(Text("Green")), ChatMessageStatus(ChatStatusRead)).Outgoing().Palette(PaletteGreen),
		ChatMessage(ChatMessageContent(Text("Orange")), ChatMessageStatus(ChatStatusRead)).Outgoing().Palette(PaletteOrange),
	)
}
