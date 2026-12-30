package hyperscript

// Morph changes target to match content, an element or HTML, changing
// only what differs, so focus, scroll and form state survive.
func Morph(target Expression, content Expression) Command {
	return command("morph " + operand(target) + " to " + operand(content))
}

// Render fills template, a TemplateScript, with fields and keeps the HTML
// it makes as It.
func Render(template Expression, fields ...Field) Command {
	written := "render " + operand(template)
	if len(fields) > 0 {
		written += " with " + namedArguments(fields)
	}
	return command(written)
}
