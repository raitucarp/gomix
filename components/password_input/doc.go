// Package password_input renders a password field with a button that shows
// or hides what was typed, and an optional strength meter: Chakra UI's
// PasswordInput.
//
// The field is a native password input, so it submits, autofills and
// validates without JavaScript; the visibility button and the meter appear
// once the page's behaviour script runs.
//
//	PasswordInput().Name("password").Placeholder("Your password")
//	PasswordInput().Name("new-password").AutoCompleteNewPassword().Strength()
package password_input

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
