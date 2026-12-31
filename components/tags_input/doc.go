// Package tags_input renders a field that turns what is typed into a list
// of tags.
//
// Enter, the delimiter (a comma by default) or pasting adds tags;
// Backspace in the empty field selects the last tag and deletes it on a
// second press; the arrow keys move between tags. Each tag submits as its
// own value under the field's name, like the options of a multiple select.
// Without JavaScript the text box submits what was typed under the same
// name, so split each value on the delimiter to read the tags either way.
//
//	TagsInput().Name("topics").DefaultValue("go", "web").Placeholder("Add a topic")
//	TagsInput().Name("emails").Pattern(`[^@\s]+@[^@\s]+`).Maximum(5)
package tags_input

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph,components/internal/messages -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
