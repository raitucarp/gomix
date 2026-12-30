package hyperscript

import "strings"

// JavaScriptCommand runs source, JavaScript embedded from a file of its
// own, and keeps what it returns as It. The script's locals are not in
// reach of source; pass values through the page, or call a function the
// JavaScript feature declares.
func JavaScriptCommand(source string) Command {
	return command("js " + strings.TrimSpace(source) + " end")
}
