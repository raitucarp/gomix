// Package avatar renders a picture of a person or an organisation, with
// their initials as the fallback: Chakra UI's Avatar and Open UI's Avatar
// (also called Persona).
//
// The initials are computed from the name on the server. A picture added
// with Image is drawn over them, so they show while it loads and wherever
// it fails to load, without any script. Without a name, a figure icon
// stands in. Group overlaps several avatars and can sum up the rest as
// "+n".
//
//	Avatar("Ada Lovelace").Image("/people/ada.jpg").SizeLarge()
//	AvatarGroup(
//		Avatar("Ada Lovelace"), Avatar("Alan Turing"), Avatar("Grace Hopper"),
//	).Max(2)
package avatar

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
