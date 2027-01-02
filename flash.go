package gomix

import "github.com/raitucarp/gomix/i18n"

// FlashLevel is how a flash message reads: good news, information, a
// warning or a failure.
type FlashLevel string

// The levels of flash messages.
const (
	FlashSuccess FlashLevel = "success"
	FlashInfo    FlashLevel = "info"
	FlashWarning FlashLevel = "warning"
	FlashError   FlashLevel = "error"
)

// FlashMessage is a message a request leaves for the next page the visitor
// sees, such as "Your post is up." after a form sends them on: its level,
// and its text, or the phrase that says it in the page's language.
type FlashMessage struct {
	Level FlashLevel `json:"l"`
	Text  string     `json:"t,omitempty"`
	// Phrase is the phrase, encoded, when the message has one.
	Phrase string `json:"p,omitempty"`
}

// flashMessages is where the session keeps the messages waiting.
var flashMessages = NewSessionKey[[]FlashMessage]("gomix-flash")

// Flashing leaves flash messages in a session; Flash makes one.
type Flashing struct {
	session *Session
}

// Flash leaves messages in the session of from's request for the next
// page the visitor sees, which shows each once with FlashAlerts. Needs
// Sessions.
//
//	Flash(page).Success("Your post is up.")
//	return SeeOther(homePath), nil
func Flash(from requested) *Flashing {
	return &Flashing{session: SessionOf(from)}
}

// Success leaves good news.
func (flashing *Flashing) Success(text string) *Flashing {
	return flashing.leave(FlashMessage{Level: FlashSuccess, Text: text})
}

// Info leaves information.
func (flashing *Flashing) Info(text string) *Flashing {
	return flashing.leave(FlashMessage{Level: FlashInfo, Text: text})
}

// Warning leaves a warning.
func (flashing *Flashing) Warning(text string) *Flashing {
	return flashing.leave(FlashMessage{Level: FlashWarning, Text: text})
}

// Error leaves word of a failure.
func (flashing *Flashing) Error(text string) *Flashing {
	return flashing.leave(FlashMessage{Level: FlashError, Text: text})
}

// SuccessPhrase leaves good news said in the language of the page that
// shows it.
func (flashing *Flashing) SuccessPhrase(phrase i18n.Phrase) *Flashing {
	return flashing.leave(FlashMessage{Level: FlashSuccess, Phrase: phrase.Encode()})
}

// InfoPhrase leaves information said in the page's language.
func (flashing *Flashing) InfoPhrase(phrase i18n.Phrase) *Flashing {
	return flashing.leave(FlashMessage{Level: FlashInfo, Phrase: phrase.Encode()})
}

// WarningPhrase leaves a warning said in the page's language.
func (flashing *Flashing) WarningPhrase(phrase i18n.Phrase) *Flashing {
	return flashing.leave(FlashMessage{Level: FlashWarning, Phrase: phrase.Encode()})
}

// ErrorPhrase leaves word of a failure said in the page's language.
func (flashing *Flashing) ErrorPhrase(phrase i18n.Phrase) *Flashing {
	return flashing.leave(FlashMessage{Level: FlashError, Phrase: phrase.Encode()})
}

// leave adds message to those waiting.
func (flashing *Flashing) leave(message FlashMessage) *Flashing {
	waiting, _ := flashMessages.GetIn(flashing.session)
	flashMessages.PutIn(flashing.session, append(waiting, message))
	return flashing
}

// TakeFlashMessages is the flash messages waiting in the session of from's
// request, which it then forgets, so each shows once.
func TakeFlashMessages(from requested) []FlashMessage {
	messages, _ := flashMessages.Take(from)
	return messages
}
