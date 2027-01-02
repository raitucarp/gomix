package code_block

import (
	"strings"

	"github.com/alecthomas/chroma/v3"
	"github.com/alecthomas/chroma/v3/lexers"
)

// tokenize splits source into lines of segments with Chroma's lexer for
// language, or into plain lines when no lexer knows the language or the
// lexer fails.
func tokenize(source string, language Language) (lines [][]segment) {
	source = strings.TrimRight(strings.ReplaceAll(source, "\r\n", "\n"), "\n")
	lexer := lexers.Get(string(language))
	if lexer == nil {
		lexer = lexers.Fallback
	}
	tokens, err := chroma.Coalesce(lexer).Tokenise(source)
	if err != nil {
		return plainLines(source)
	}
	// The tokens panic when the lexer fails partway through, such as when
	// a regular expression times out: the code then shows plain.
	defer func() {
		if recover() != nil {
			lines = plainLines(source)
		}
	}()

	lines = [][]segment{nil}
	for token := range tokens {
		kind := kindOf(token.Type)
		for index, text := range strings.Split(token.Value, "\n") {
			if index > 0 {
				lines = append(lines, nil)
			}
			if text != "" {
				lines[len(lines)-1] = append(lines[len(lines)-1], segment{kind: kind, text: text})
			}
		}
	}
	// A lexer may end the code with a newline of its own.
	if len(lines) > 1 && len(lines[len(lines)-1]) == 0 {
		lines = lines[:len(lines)-1]
	}
	return lines
}

// plainLines splits source into lines of unhighlighted text.
func plainLines(source string) [][]segment {
	var lines [][]segment
	for _, text := range strings.Split(source, "\n") {
		lines = append(lines, []segment{{kind: kindPlain, text: text}})
	}
	return lines
}

// kindOf maps a Chroma token type to the kind it is coloured as.
func kindOf(tokenType chroma.TokenType) tokenKind {
	switch {
	case tokenType == chroma.KeywordType:
		return kindType
	case tokenType == chroma.KeywordConstant:
		return kindConstant
	case tokenType.InCategory(chroma.Keyword):
		return kindKeyword
	case tokenType.InSubCategory(chroma.NameFunction), tokenType == chroma.NameDecorator:
		return kindFunction
	case tokenType.InSubCategory(chroma.NameBuiltin):
		return kindBuiltin
	case tokenType == chroma.NameTag:
		return kindTag
	case tokenType == chroma.NameAttribute, tokenType == chroma.NameProperty:
		return kindAttribute
	case tokenType == chroma.NameClass, tokenType == chroma.NameNamespace, tokenType == chroma.NameException:
		return kindType
	case tokenType == chroma.NameConstant, tokenType == chroma.NameEntity:
		return kindConstant
	case tokenType.InSubCategory(chroma.LiteralString):
		return kindString
	case tokenType.InSubCategory(chroma.LiteralNumber):
		return kindNumber
	case tokenType.InCategory(chroma.Comment):
		return kindComment
	case tokenType.InCategory(chroma.Operator):
		return kindOperator
	case tokenType.InCategory(chroma.Punctuation):
		return kindPunctuation
	case tokenType == chroma.GenericDeleted:
		return kindDeleted
	case tokenType == chroma.GenericInserted:
		return kindInserted
	case tokenType == chroma.GenericHeading, tokenType == chroma.GenericSubheading:
		return kindHeading
	case tokenType == chroma.GenericEmph:
		return kindEmphasis
	case tokenType == chroma.GenericStrong:
		return kindStrong
	}
	return kindPlain
}
