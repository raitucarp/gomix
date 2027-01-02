package formatdate

// Locale is a BCP 47 language tag, such as "en-US" or "de-CH". Any tag is
// accepted: the server writes a date in the closest language gomix speaks,
// with the Unicode CLDR's data for that language, or in English when none
// is close.
type Locale string

// Some of the locales the server formats exactly; a Locale of any other
// language gomix speaks, such as Locale(i18n.Korean), is written exactly
// as well.
const (
	English             Locale = "en-US"
	BritishEnglish      Locale = "en-GB"
	German              Locale = "de-DE"
	French              Locale = "fr-FR"
	Spanish             Locale = "es-ES"
	BrazilianPortuguese Locale = "pt-BR"
	Japanese            Locale = "ja-JP"
	Indonesian          Locale = "id-ID"
)
