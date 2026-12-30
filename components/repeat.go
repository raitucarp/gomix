package components

import "github.com/raitucarp/gomix/element"

// Repeat is count components built by build, which gets each one's index,
// for things counted rather than listed, such as placeholders or stars.
// It writes no element of its own.
func Repeat(count int, build func(index int) IsComponent) IsComponent {
	children := make([]element.IsElement, 0, max(count, 0))
	for index := range max(count, 0) {
		children = append(children, build(index))
	}
	return element.Fragment(children...)
}
