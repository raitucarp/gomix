package hyperscript

// GoTo moves the page to url.
func GoTo(url Expression) *GoCommand { return &GoCommand{url: url} }

// GoCommand moves to another page.
type GoCommand struct {
	url       Expression
	newWindow bool
}

// InNewWindow opens url in a new window instead.
func (navigation *GoCommand) InNewWindow() *GoCommand {
	navigation.newWindow = true
	return navigation
}

// HyperscriptCommand is the hyperscript that moves.
func (navigation *GoCommand) HyperscriptCommand() string {
	written := "go to url " + operand(navigation.url)
	if navigation.newWindow {
		written += " in new window"
	}
	return written
}

// GoBack moves to the page before, as the browser's back button does.
func GoBack() Command { return command("go back") }
