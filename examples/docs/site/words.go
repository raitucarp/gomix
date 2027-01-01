package site

// Words are what a page says: text as it is written, or a phrase, which
// the page says in its own language.
type Words interface {
	string | LanguagePhrase
}

// said is words as a page shows them: text as it is, or a phrase in the
// page's language.
func said[Said Words](words Said) *HtmlElement {
	if phrase, isPhrase := any(words).(LanguagePhrase); isPhrase {
		return Translation(phrase)
	}
	return Text(any(words).(string))
}

// labelled names an element for assistive technology with words.
func labelled[Said Words](named *HtmlElement, words Said) *HtmlElement {
	if phrase, isPhrase := any(words).(LanguagePhrase); isPhrase {
		return named.AriaTranslation("label", phrase)
	}
	return named.Aria("label", any(words).(string))
}

// written marks a block whose words are plain text as English, which the
// site's pages are written in, so a page in another language still reads
// and lays them out as English: left to right on an Arabic page, with its
// full stop at the end. A phrase is said in the page's language, and its
// block keeps the page's.
func written[Said Words](block *HtmlElement, words Said) *HtmlElement {
	if _, isPhrase := any(words).(LanguagePhrase); !isPhrase {
		block.InLanguage(LanguageEnglish)
	}
	return block
}
