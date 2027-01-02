package main

// language is a language gomix speaks, as the generated code names it
// and as the CLDR files it.
type language struct {
	// tag is the language's BCP 47 tag in gomix.
	tag string
	// expression names the language in the generated code.
	expression string
	// cldr is the locale the CLDR files the language under.
	cldr string
	// relative is whether the language has relative times of its own;
	// British English takes those of English.
	relative bool
}

// languages are the languages gomix speaks, English first, with British
// English after it, whose dates differ from American English's.
var languages = []language{
	{"en", "i18n.English", "en", true},
	{"en-GB", "i18n.Language(BritishEnglish)", "en-GB", false},
	{"id", "i18n.Indonesian", "id", true},
	{"ms", "i18n.Malay", "ms", true},
	{"jv", "i18n.Javanese", "jv", true},
	{"zh-Hans", "i18n.ChineseSimplified", "zh-Hans", true},
	{"zh-Hant", "i18n.ChineseTraditional", "zh-Hant", true},
	{"ja", "i18n.Japanese", "ja", true},
	{"ko", "i18n.Korean", "ko", true},
	{"vi", "i18n.Vietnamese", "vi", true},
	{"th", "i18n.Thai", "th", true},
	{"fil", "i18n.Filipino", "fil", true},
	{"hi", "i18n.Hindi", "hi", true},
	{"bn", "i18n.Bengali", "bn", true},
	{"ur", "i18n.Urdu", "ur", true},
	{"ta", "i18n.Tamil", "ta", true},
	{"te", "i18n.Telugu", "te", true},
	{"mr", "i18n.Marathi", "mr", true},
	{"ar", "i18n.Arabic", "ar", true},
	{"he", "i18n.Hebrew", "he", true},
	{"fa", "i18n.Persian", "fa", true},
	{"tr", "i18n.Turkish", "tr", true},
	{"ru", "i18n.Russian", "ru", true},
	{"uk", "i18n.Ukrainian", "uk", true},
	{"pl", "i18n.Polish", "pl", true},
	{"cs", "i18n.Czech", "cs", true},
	{"de", "i18n.German", "de", true},
	{"nl", "i18n.Dutch", "nl", true},
	{"fr", "i18n.French", "fr", true},
	{"es", "i18n.Spanish", "es", true},
	{"pt-BR", "i18n.PortugueseBrazil", "pt", true},
	{"pt-PT", "i18n.PortuguesePortugal", "pt-PT", true},
	{"it", "i18n.Italian", "it", true},
	{"sv", "i18n.Swedish", "sv", true},
	{"da", "i18n.Danish", "da", true},
	{"nb", "i18n.Norwegian", "nb", true},
	{"fi", "i18n.Finnish", "fi", true},
	{"el", "i18n.Greek", "el", true},
	{"ro", "i18n.Romanian", "ro", true},
	{"hu", "i18n.Hungarian", "hu", true},
	{"sw", "i18n.Swahili", "sw", true},
}
