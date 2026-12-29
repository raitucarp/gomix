package formatbyte

// Locale is a BCP 47 language tag, such as "en-US" or "de-CH". Numbers
// are written as FormatNumber writes them for the tag.
type Locale string

// The locales the server formats exactly.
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
