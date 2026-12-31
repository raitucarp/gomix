package i18n

import bcp47 "golang.org/x/text/language"

// Direction is the way a language's lines run.
type Direction string

const (
	LeftToRight Direction = "ltr"
	RightToLeft Direction = "rtl"
)

// rightToLeftScripts are the scripts written right to left that languages
// are written in today.
var rightToLeftScripts = map[bcp47.Script]bool{}

func init() {
	for _, code := range []string{"Adlm", "Arab", "Hebr", "Mand", "Mend", "Nkoo", "Rohg", "Samr", "Syrc", "Thaa", "Yezi"} {
		rightToLeftScripts[bcp47.MustParseScript(code)] = true
	}
}

// Direction is the way the language's lines run, from the script it is
// written in: right to left for Arabic, Hebrew, Persian, Urdu, Pashto,
// Yiddish or Dhivehi, and for az-Arab; left to right for the rest.
func (language Language) Direction() Direction {
	script, _ := language.tag().Script()
	if rightToLeftScripts[script] {
		return RightToLeft
	}
	return LeftToRight
}
