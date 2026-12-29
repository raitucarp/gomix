package color_picker

import (
	"regexp"
	"strings"
)

// hexadecimalColor matches a hex colour of 3, 4, 6 or 8 digits.
var hexadecimalColor = regexp.MustCompile(`^#?([0-9a-fA-F]{3,4}|[0-9a-fA-F]{6}|[0-9a-fA-F]{8})$`)

// nativeValue turns a colour into the "#rrggbb" a native colour input
// takes. Only hex colours convert; anything else, which the behaviour
// script still reads, leaves the native input black.
func nativeValue(color string) string {
	match := hexadecimalColor.FindStringSubmatch(strings.TrimSpace(color))
	if match == nil {
		return "#000000"
	}
	digits := strings.ToLower(match[1])
	if len(digits) <= 4 {
		var doubled strings.Builder
		for _, digit := range digits[:3] {
			doubled.WriteRune(digit)
			doubled.WriteRune(digit)
		}
		return "#" + doubled.String()
	}
	return "#" + digits[:6]
}
