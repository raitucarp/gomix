package chat

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/messages"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// TypingIndicatorComponent shows that someone is writing a message.
type TypingIndicatorComponent struct {
	element *element.HtmlElement
	label   *element.HtmlElement
}

// TypingIndicator renders three bouncing dots in a bubble, and says "name
// is typing" to assistive technology; with no name, "Someone is typing".
// It is a status region: render it in the log while the other person
// writes, and replace it with their message.
func TypingIndicator(name string) *TypingIndicatorComponent {
	part := element.Div().Element()
	typingRecipe.Part(part, ui.RootPart)
	part.Role("status")

	bubble := element.Span().Element()
	typingRecipe.Part(bubble, partBubble)
	bubble.Aria("hidden", "true")
	for range 3 {
		dot := element.Span().Element()
		typingRecipe.Part(dot, partDot)
		bubble.Children(dot)
	}

	phrase := messages.Messages.SomeoneIsTyping()
	if name != "" {
		phrase = messages.Messages.IsTyping(name)
	}
	// The page replaces a translation's own element with its text, so the
	// label is an element around it.
	label := element.Span().Element()
	typingRecipe.Part(label, partLabel)
	label.Children(element.Translation(phrase))

	part.Children(bubble, label)
	return &TypingIndicatorComponent{element: part, label: label}
}

// Avatar shows avatar, usually an Avatar, before the dots, lined up with
// the avatars of the messages.
func (indicator *TypingIndicatorComponent) Avatar(avatar components.IsComponent) *TypingIndicatorComponent {
	holder := element.Div().Element()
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
func (indicator *TypingIndicatorComponent) Id(identifier element.ElementIdentifier) *TypingIndicatorComponent {
	indicator.element.AddAttribute("id", string(identifier))
	return indicator
}

// Element returns the indicator's element.
func (indicator *TypingIndicatorComponent) Element() *element.HtmlElement { return indicator.element }

// Component returns the indicator for utility styles.
func (indicator *TypingIndicatorComponent) Component() *components.Comp {
	return &components.Comp{El: indicator.element}
}

// shownLabelAttribute marks a label written on the page.
const shownLabelAttribute = "data-shown"

// typingRecipe is the typing indicator's default look. Apps can extend it.
var typingRecipe = ui.NewRecipe("chat-typing-indicator",
	ui.RecipeBase(
		ui.RootStyle(styles.Flex(), styles.ItemsCenter(), styles.Gap(3), styles.TextSm(), styles.TextColor(ui.TokenInkSoft)),
		ui.PartStyle(partAvatar, styles.Flex(), styles.FlexNone()),
		ui.PartStyle(partBubble,
			styles.InlineFlex(), styles.ItemsCenter(), styles.GapBy(value.Rem(0.25)), styles.Px(4), styles.PyBy(value.Rem(0.875)),
			styles.Rounded2xl(), styles.RoundedEs(value.Rem(0.25)), styles.BgColor(ui.TokenSurfaceTint),
		),
		ui.PartStyle(partDot, styles.Block(), styles.WBy(value.Rem(0.375)), styles.HValueBy(value.Rem(0.375)), styles.RoundedFull(), styles.BgColor(ui.TokenInkSoft)),
		ui.PartStyle(partLabel, styles.SrOnly(), styles.Data(styles.SelectorParam("shown"), styles.NotSrOnly())),
	),
	ui.RecipeStylesheet(typingStylesheet),
)
