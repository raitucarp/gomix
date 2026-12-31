package chat

// TypingIndicatorComponent shows that someone is writing a message.
type TypingIndicatorComponent struct {
	element *HtmlElement
	label   *HtmlElement
}

// TypingIndicator renders three bouncing dots in a bubble, and says "name
// is typing" to assistive technology; with no name, "Someone is typing".
// It is a status region: render it in the log while the other person
// writes, and replace it with their message.
func TypingIndicator(name string) *TypingIndicatorComponent {
	element := Div().Element()
	typingRecipe.Part(element, RootPart)
	element.Role("status")

	bubble := Span().Element()
	typingRecipe.Part(bubble, partBubble)
	bubble.Aria("hidden", "true")
	for range 3 {
		dot := Span().Element()
		typingRecipe.Part(dot, partDot)
		bubble.Children(dot)
	}

	phrase := Messages.SomeoneIsTyping()
	if name != "" {
		phrase = Messages.IsTyping(name)
	}
	// The page replaces a translation's own element with its text, so the
	// label is an element around it.
	label := Span().Element()
	typingRecipe.Part(label, partLabel)
	label.Children(Translation(phrase))

	element.Children(bubble, label)
	return &TypingIndicatorComponent{element: element, label: label}
}

// Avatar shows avatar, usually an Avatar, before the dots, lined up with
// the avatars of the messages.
func (indicator *TypingIndicatorComponent) Avatar(avatar IsComponent) *TypingIndicatorComponent {
	holder := Div().Element()
	typingRecipe.Part(holder, partAvatar)
	holder.Aria("hidden", "true")
	holder.Children(avatar.Element())
	node := indicator.element.GetNode()
	node.InsertBefore(holder.GetNode(), node.FirstChild)
	return indicator
}

// ShowLabel writes "name is typing" beside the dots, rather than only
// saying it to assistive technology.
func (indicator *TypingIndicatorComponent) ShowLabel() *TypingIndicatorComponent {
	indicator.label.AddAttributeBool(shownLabelAttribute)
	return indicator
}

// Id sets the indicator's id, which htmx can target to replace it.
func (indicator *TypingIndicatorComponent) Id(identifier string) *TypingIndicatorComponent {
	indicator.element.AddAttribute("id", identifier)
	return indicator
}

// Element returns the indicator's element.
func (indicator *TypingIndicatorComponent) Element() *HtmlElement { return indicator.element }

// Component returns the indicator for utility styles.
func (indicator *TypingIndicatorComponent) Component() *Comp {
	return &Comp{El: indicator.element}
}

// shownLabelAttribute marks a label written on the page.
const shownLabelAttribute = "data-shown"

// typingRecipe is the typing indicator's default look. Apps can extend it.
var typingRecipe = NewRecipe("chat-typing-indicator",
	RecipeBase(
		RootStyle(Flex(), ItemsCenter(), Gap(3), TextSm(), TextColor(TokenInkSoft)),
		PartStyle(partAvatar, Flex(), FlexNone()),
		PartStyle(partBubble,
			InlineFlex(), ItemsCenter(), GapBy(Rem(0.25)), Px(4), PyBy(Rem(0.875)),
			Rounded2xl(), RoundedEs(Rem(0.25)), BgColor(TokenSurfaceTint),
		),
		PartStyle(partDot, Block(), WBy(Rem(0.375)), HValueBy(Rem(0.375)), RoundedFull(), BgColor(TokenInkSoft)),
		PartStyle(partLabel, SrOnly(), CssData(SelectorParam("shown"), NotSrOnly())),
	),
	RecipeStylesheet(typingStylesheet),
)
