package generatedname

import (
	"strconv"
	"strings"
)

// rewrite returns text with the placeholder of every name in it swapped
// for what write writes for the number the name was declared with.
func rewrite(text string, write func(result *strings.Builder, declared int64)) string {
	index := strings.Index(text, marker)
	if index < 0 {
		return text
	}
	var result strings.Builder
	result.Grow(len(text))
	for index >= 0 {
		start := index + len(marker)
		end := start + digits
		declared, isName := declaredNumber(text, start, end)
		if isName {
			result.WriteString(text[:index])
			write(&result, declared)
			text = text[end:]
		} else {
			result.WriteString(text[:start])
			text = text[start:]
		}
		index = strings.Index(text, marker)
	}
	result.WriteString(text)
	return result.String()
}

// declaredNumber reads the number a placeholder was declared with from
// text between start and end, and reports whether a placeholder's number
// is there.
func declaredNumber(text string, start int, end int) (int64, bool) {
	if end > len(text) {
		return 0, false
	}
	var number int64
	for _, digit := range []byte(text[start:end]) {
		if digit < '0' || digit > '9' {
			return 0, false
		}
		number = number*10 + int64(digit-'0')
	}
	return number, number > 0
}

// writeNumber writes number in as few digits as it takes.
func writeNumber(result *strings.Builder, number int64) {
	var written [digits]byte
	result.Write(strconv.AppendInt(written[:0], number, 10))
}
