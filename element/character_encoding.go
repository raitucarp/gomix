package element

// CharacterEncoding is how a page's text is written as bytes. HTML allows
// only UTF-8 now.
type CharacterEncoding string

// CharacterEncodingUTF8 is UTF-8, the encoding of the web.
const CharacterEncodingUTF8 CharacterEncoding = "utf-8"
