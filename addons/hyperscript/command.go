package hyperscript

import "strings"

// Command is something a feature does, such as adding a class or fetching
// a page. Commands run one after another.
type Command interface {
	// HyperscriptCommand is the hyperscript that runs it.
	HyperscriptCommand() string
}

// command is a command written as it reads.
type command string

// HyperscriptCommand is the hyperscript that runs the command.
func (written command) HyperscriptCommand() string { return string(written) }

// commands joins commands to run one after another.
func commands(list []Command) string {
	written := make([]string, 0, len(list))
	for _, each := range list {
		if each == nil {
			continue
		}
		if text := each.HyperscriptCommand(); text != "" {
			written = append(written, text)
		}
	}
	return strings.Join(written, " then ")
}

// body writes commands as the body of a block: the commands, or a command
// that does nothing when there are none, since a block cannot be empty.
func body(list []Command) string {
	written := commands(list)
	if written == "" {
		return "get it"
	}
	return written
}
