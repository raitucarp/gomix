package chat

import (
	"strings"
	"testing"
	"time"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

var sentAt = time.Date(2027, time.January, 1, 9, 41, 0, 0, time.UTC)

func conversation() *RootComponent {
	return Root(
		Header(element.Text("Ana Lima")),
		Log(
			DayDivider(element.Text("Today")),
			Message(
				MessageContent(element.Text("Is my order on its way?")),
				MessageTime(sentAt),
				MessageAuthor(element.Text("Ana Lima")),
				MessageAvatar(element.Text("AL")),
			),
			Message(MessageContent(element.Text("It left this morning.")), MessageStatus(StatusRead)).Outgoing(),
			TypingIndicator("Ana Lima"),
		),
		Composer(),
	)
}

// assertInOrder fails the test unless each of wants appears in html after
// the one before it.
func assertInOrder(t *testing.T, html string, wants ...string) {
	t.Helper()
	at := 0
	for _, want := range wants {
		index := strings.Index(html[at:], want)
		if index < 0 {
			t.Fatalf("want %s after position %d in:\n%s", want, at, html)
		}
		at += index + len(want)
	}
}

func TestChatStacksHeaderLogAndComposer(t *testing.T) {
	html := conversation().Element().Render()
	assertInOrder(t, html,
		`<section class="gomix-chat"`, `<header class="gomix-chat__header"`,
		`class="gomix-chat__log"`, `<form class="gomix-chat-composer"`,
	)
}

func TestLogIsAKeyboardScrollableLiveRegion(t *testing.T) {
	html := Log().Id("messages").Element().Render()
	for _, want := range []string{`role="log"`, `aria-label="Conversation"`, `tabindex="0"`, `id="messages"`} {
		if !strings.Contains(html, want) {
			t.Errorf("the log lacks %s:\n%s", want, html)
		}
	}
	if html := Log().Label("Support").Element().Render(); !strings.Contains(html, `aria-label="Support"`) || strings.Contains(html, "data-gomix-phrase-aria-label") {
		t.Errorf("Label does not replace the translated name:\n%s", html)
	}
}

func TestMessagePlacesItsPartsWhateverTheirOrder(t *testing.T) {
	html := Message(
		MessageStatus(StatusSent),
		MessageContent(element.Text("Hello")),
		MessageTime(sentAt),
		MessageAuthor(element.Text("Ana")),
		MessageAvatar(element.Text("A")),
	).Element().Render()
	assertInOrder(t, html,
		`<article class="gomix-chat-message"`, `data-part="avatar"`, `aria-hidden="true"`,
		`data-part="body"`, `data-part="header"`, `data-part="time"`, `datetime="2027-01-01T09:41:00Z"`,
		`data-part="author"`, `data-part="content"`, "Hello", `data-part="footer"`, `data-status="sent"`,
	)
}

func TestMessageIsIncomingUnlessOutgoing(t *testing.T) {
	if html := Message(MessageContent(element.Text("Hi"))).Element().Render(); !strings.Contains(html, `data-direction="incoming"`) {
		t.Errorf("a message is not incoming by default:\n%s", html)
	}
	if html := Message(MessageContent(element.Text("Hi"))).Outgoing().Element().Render(); !strings.Contains(html, `data-direction="outgoing"`) {
		t.Errorf("Outgoing is not set:\n%s", html)
	}
}

func TestMessageOmitsTheHeaderAndFooterItHasNoPartsFor(t *testing.T) {
	html := Message(MessageContent(element.Text("Hi"))).Element().Render()
	for _, unwanted := range []string{`data-part="header"`, `data-part="footer"`} {
		if strings.Contains(html, unwanted) {
			t.Errorf("an empty %s is rendered:\n%s", unwanted, html)
		}
	}
}

func TestStreamingMarksTheMessageBusyAndItsLastContent(t *testing.T) {
	html := Message(MessageContent(element.Text("One")), MessageContent(element.Text("Two"))).Streaming().Element().Render()
	if !strings.Contains(html, `aria-busy="true"`) {
		t.Errorf("a streaming message is not busy:\n%s", html)
	}
	if strings.Count(html, streamingAttribute) != 1 || strings.Index(html, streamingAttribute) < strings.Index(html, "One") {
		t.Errorf("the caret does not follow the last content only:\n%s", html)
	}
}

func TestStatusNamesItselfForAssistiveTechnology(t *testing.T) {
	for status, name := range map[Status]string{
		StatusSending: "Sending", StatusSent: "Sent", StatusDelivered: "Delivered", StatusRead: "Read", StatusFailed: "Not sent",
	} {
		html := MessageStatus(status).Element().Render()
		if !strings.Contains(html, ">"+name+"<") || !strings.Contains(html, `data-part="status-label"`) || !strings.Contains(html, "<svg") {
			t.Errorf("status %s lacks its icon or its name %q:\n%s", status, name, html)
		}
	}
}

func TestTypingIndicatorIsAStatusWithHiddenDots(t *testing.T) {
	html := TypingIndicator("Ana").Element().Render()
	assertInOrder(t, html, `role="status"`, `data-part="bubble"`, `aria-hidden="true"`, `data-part="dot"`, `data-part="label"`, "Ana is typing")
	if count := strings.Count(html, `data-part="dot"`); count != 3 {
		t.Errorf("the indicator has %d dots, want 3", count)
	}
	if html := TypingIndicator("").Element().Render(); !strings.Contains(html, "Someone is typing") {
		t.Errorf("an indicator without a name does not say someone is typing:\n%s", html)
	}
	if html := TypingIndicator("Ana").Avatar(element.Text("A")).ShowLabel().Element().Render(); !strings.Contains(html, "data-shown") {
		t.Errorf("ShowLabel does not mark the label:\n%s", html)
	} else {
		assertInOrder(t, html, `data-part="avatar"`, `data-part="bubble"`)
	}
}

func TestComposerSubmitsALabelledFieldWithASendButton(t *testing.T) {
	html := Composer(element.Text("Emoji"), ComposerActions(element.Text("Attach"))).Name("text").Placeholder("Write a message").Element().Render()
	assertInOrder(t, html,
		`<form class="gomix-chat-composer"`, `data-part="actions"`, "Attach",
		`<textarea`, `name="text"`, `aria-label="Message"`, `data-submit-on-enter`,
		"Emoji", `type="submit"`, `aria-label="Send message"`,
	)
	if !strings.Contains(html, "required") || !strings.Contains(html, "data-autoresize") {
		t.Errorf("the field is not required or does not grow:\n%s", html)
	}
}

func TestComposerDisabledDisablesFieldAndButton(t *testing.T) {
	html := Composer().Disabled().Element().Render()
	if count := strings.Count(html, "disabled"); count < 2 {
		t.Errorf("want the field and the button disabled:\n%s", html)
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := Message(MessageContent(element.Text("Hi"))).Variant(Plain).Size(SizeLg).Element().Render()
	short := Message(MessageContent(element.Text("Hi"))).VariantPlain().SizeLarge().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
}

func TestRecipesAreValidCSS(t *testing.T) {
	for _, rules := range [][]string{recipe.CSS(theme.Default), messageRecipe.CSS(theme.Default), groupRecipe.CSS(theme.Default), typingRecipe.CSS(theme.Default), composerRecipe.CSS(theme.Default)} {
		assertValidRecipe(t, rules)
	}
	all := strings.Join(messageRecipe.CSS(theme.Default), "\n")
	for _, want := range []string{
		`.gomix-chat-message[data-direction="outgoing"]`, "flex-direction:row-reverse",
		":is([data-scope=chat-message-group] > [data-scope=chat-message] ~ [data-scope=chat-message] *)",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("message recipe CSS lacks %s:\n%s", want, all)
		}
	}
}

func TestPagesGetTheKeyframesOfTheCaretAndTheDots(t *testing.T) {
	page := element.Div(Message(MessageContent(element.Text("Hi"))).Streaming(), TypingIndicator("Ana")).Element()
	stylesheet := components.PageStyles(theme.Default, page.GetNode())
	for _, want := range []string{"@keyframes gomix-chat-caret", "@keyframes gomix-chat-typing", "prefers-reduced-motion"} {
		if !strings.Contains(stylesheet, want) {
			t.Errorf("the page's styles lack %s", want)
		}
	}
}

// assertValidRecipe fails the test if a rule does not parse as CSS or has a
// declaration without a value.
func assertValidRecipe(t *testing.T, rules []string) {
	t.Helper()
	for _, rule := range rules {
		lexer := css.NewParser(parse.NewInputString(rule), false)
		for {
			grammar, _, data := lexer.Next()
			if grammar == css.ErrorGrammar {
				if err := lexer.Err(); err != nil && err.Error() != "EOF" {
					t.Errorf("invalid CSS %q: %v", rule, err)
				}
				break
			}
			if grammar == css.DeclarationGrammar && len(lexer.Values()) == 0 {
				t.Errorf("empty declaration %s in %q", data, rule)
			}
		}
	}
}
