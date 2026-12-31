package socialcard

import (
	"strings"

	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
)

// ellipsis ends a line that had to be cut short.
const ellipsis = "…"

// lines breaks text into at most limit lines no wider than width, cutting
// the last short with an ellipsis when the text runs on. It reports
// whether every word fitted.
func lines(face font.Face, text string, width int, limit int) ([]string, bool) {
	words := strings.Fields(text)
	maximum := fixed.I(width)
	var broken []string
	line := ""
	for index, word := range words {
		candidate := strings.TrimSpace(line + " " + word)
		if line == "" || font.MeasureString(face, candidate) <= maximum {
			line = candidate
			continue
		}
		if len(broken) == limit-1 {
			return append(broken, shortened(face, line+" "+strings.Join(words[index:], " "), maximum)), false
		}
		broken = append(broken, line)
		line = word
	}
	if line != "" {
		broken = append(broken, line)
	}
	return broken, true
}

// shortened cuts text to fit width with an ellipsis, at a word if it can.
func shortened(face font.Face, text string, width fixed.Int26_6) string {
	if font.MeasureString(face, text) <= width {
		return text
	}
	runes := []rune(text)
	for end := len(runes); end > 0; end-- {
		cut := strings.TrimSpace(string(runes[:end]))
		if space := strings.LastIndex(cut, " "); space > len(cut)/2 && end < len(runes) && runes[end] != ' ' {
			cut = cut[:space]
		}
		if font.MeasureString(face, cut+ellipsis) <= width {
			return cut + ellipsis
		}
	}
	return ellipsis
}
