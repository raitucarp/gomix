package hyperscript

// Ask asks the reader question in the browser's prompt and keeps their
// answer as It, null when they cancel.
func Ask(question Expression) Command { return command("ask " + operand(question)) }

// Answer tells the reader message in the browser's alert.
func Answer(message Expression) Command { return command("answer " + operand(message)) }

// AnswerChoosing asks the reader question in the browser's confirm and
// keeps choice as It when they agree, and otherwise when they do not.
func AnswerChoosing(question Expression, choice Expression, otherwise Expression) Command {
	return command("answer " + operand(question) + " with " + operand(choice) + " or " + operand(otherwise))
}

// Speak reads text aloud with the browser's voice.
func Speak(text Expression) *SpeakCommand { return &SpeakCommand{text: text} }

// SpeakCommand reads text aloud.
type SpeakCommand struct {
	text     Expression
	settings []string
}

// Voice reads with the voice of this name.
func (speak *SpeakCommand) Voice(name Expression) *SpeakCommand { return speak.with("voice", name) }

// Rate reads at this speed, 1 being normal.
func (speak *SpeakCommand) Rate(rate float64) *SpeakCommand { return speak.with("rate", Number(rate)) }

// Pitch reads at this pitch, 1 being normal.
func (speak *SpeakCommand) Pitch(pitch float64) *SpeakCommand {
	return speak.with("pitch", Number(pitch))
}

// Volume reads at this volume, from 0 to 1.
func (speak *SpeakCommand) Volume(volume float64) *SpeakCommand {
	return speak.with("volume", Number(volume))
}

func (speak *SpeakCommand) with(setting string, value Expression) *SpeakCommand {
	speak.settings = append(speak.settings, " with "+setting+" "+operand(value))
	return speak
}

// HyperscriptCommand is the hyperscript that speaks.
func (speak *SpeakCommand) HyperscriptCommand() string {
	written := "speak " + operand(speak.text)
	for _, setting := range speak.settings {
		written += setting
	}
	return written
}
