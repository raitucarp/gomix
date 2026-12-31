package i18n

import bcp47 "golang.org/x/text/language"

// Language is a language an app can speak, as a BCP 47 tag such as id,
// pt-BR or zh-Hant.
type Language string

// The languages gomix ships built-in translations for. Any other BCP 47
// tag works as well: its name, writing direction and plural rules come
// from the Unicode CLDR, as these languages' do.
const (
	English            Language = "en"
	Indonesian         Language = "id"
	Malay              Language = "ms"
	Javanese           Language = "jv"
	ChineseSimplified  Language = "zh-Hans"
	ChineseTraditional Language = "zh-Hant"
	Japanese           Language = "ja"
	Korean             Language = "ko"
	Vietnamese         Language = "vi"
	Thai               Language = "th"
	Filipino           Language = "fil"
	Hindi              Language = "hi"
	Bengali            Language = "bn"
	Urdu               Language = "ur"
	Tamil              Language = "ta"
	Telugu             Language = "te"
	Marathi            Language = "mr"
	Arabic             Language = "ar"
	Hebrew             Language = "he"
	Persian            Language = "fa"
	Turkish            Language = "tr"
	Russian            Language = "ru"
	Ukrainian          Language = "uk"
	Polish             Language = "pl"
	Czech              Language = "cs"
	German             Language = "de"
	Dutch              Language = "nl"
	French             Language = "fr"
	Spanish            Language = "es"
	PortugueseBrazil   Language = "pt-BR"
	PortuguesePortugal Language = "pt-PT"
	Italian            Language = "it"
	Swedish            Language = "sv"
	Danish             Language = "da"
	Norwegian          Language = "nb"
	Finnish            Language = "fi"
	Greek              Language = "el"
	Romanian           Language = "ro"
	Hungarian          Language = "hu"
	Swahili            Language = "sw"
)

// Languages are the languages gomix ships built-in translations for, in
// the order a language picker lists them.
var Languages = []Language{
	English, Indonesian, Malay, Javanese, ChineseSimplified, ChineseTraditional, Japanese, Korean,
	Vietnamese, Thai, Filipino, Hindi, Bengali, Urdu, Tamil, Telugu, Marathi, Arabic, Hebrew,
	Persian, Turkish, Russian, Ukrainian, Polish, Czech, German, Dutch, French, Spanish,
	PortugueseBrazil, PortuguesePortugal, Italian, Swedish, Danish, Norwegian, Finnish, Greek,
	Romanian, Hungarian, Swahili,
}

// Parse reads a BCP 47 tag as a Language, written the standard way:
// zh-tw becomes zh-TW, and the old tag in becomes id.
func Parse(text string) (Language, error) {
	tag, err := bcp47.Parse(text)
	if err != nil {
		return "", err
	}
	return Language(tag.String()), nil
}

// Base is the language without its region or script: pt for pt-BR, zh
// for zh-Hant.
func (language Language) Base() Language {
	base, _ := language.tag().Base()
	return Language(base.String())
}

// tag is the language as the BCP 47 package reads it.
func (language Language) tag() bcp47.Tag { return bcp47.Make(string(language)) }

// fallbacks are the languages to try in turn for a message: the language,
// then each broader one the Unicode CLDR names, so es-MX falls back to
// es-419 and then es, and zh-TW to zh-Hant.
func (language Language) fallbacks() []Language {
	var tried []Language
	for tag := language.tag(); tag != bcp47.Und; tag = tag.Parent() {
		tried = append(tried, Language(tag.String()))
	}
	if len(tried) == 0 {
		return []Language{language}
	}
	return tried
}
