package reference

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// summary is a package's synopsis without the "Package name" go doc
// comments open with, which the page's title already says: "Package
// button renders a button." becomes "Renders a button.".
func summary(documented ReferencePackage) string {
	text := documented.Synopsis
	for _, opening := range []string{"Package " + documented.Name + " ", "package " + documented.Name + " "} {
		if rest, found := strings.CutPrefix(text, opening); found {
			text = rest
			break
		}
	}
	first, size := utf8.DecodeRuneInString(text)
	if size == 0 {
		return ""
	}
	return string(unicode.ToUpper(first)) + text[size:]
}
