package main

import (
	"fmt"
	"strings"
)

// writeRelatives writes relative_languages.go: how each language writes
// relative times.
func writeRelatives(path string, relatives []languageRelative) error {
	var code strings.Builder
	code.WriteString(generatedHeader)
	code.WriteString(`// languageRelatives are how the languages gomix speaks write a time some
// units away, English first, as the Unicode CLDR writes them: for each
// unit, the future and the past by plural category, then the words for
// nearby units where the language has them, by offset: -1 for the previous
// unit, 0 for the current one, 1 for the next, and -2 and 2 for the day
// before yesterday and the day after tomorrow.
var languageRelatives = []languageRelative{
`)
	for _, relative := range relatives {
		fmt.Fprintf(&code, "{%s, map[timeUnit]relativeUnit{\n", relative.language.expression)
		for _, unit := range relativeUnits {
			read := relative.units[unit.field]
			fmt.Fprintf(&code, "%s: {%s, %s, %s},\n", unit.expression, pluralLiteral(read.future), pluralLiteral(read.past), wordsLiteral(read.words))
		}
		code.WriteString("}},\n")
	}
	code.WriteString("}\n")
	return writeGo(path, code.String())
}

// pluralLiteral writes patterns by plural category as pluralForms.
func pluralLiteral(patterns map[string]string) string {
	var entries []string
	for _, category := range pluralCategories {
		if pattern, found := patterns[category.key]; found {
			entries = append(entries, category.expression+": "+quote(pattern))
		}
	}
	return "pluralForms{" + strings.Join(entries, ", ") + "}"
}

// wordsLiteral writes words by offset as offsetWords.
func wordsLiteral(words map[string]string) string {
	var entries []string
	for _, offset := range wordOffsets {
		if word, found := words[offset]; found {
			entries = append(entries, offset+": "+quote(word))
		}
	}
	return "offsetWords{" + strings.Join(entries, ", ") + "}"
}
