package highlight

import (
	"strings"

	"github.com/alecthomas/chroma/v3"
	"github.com/alecthomas/chroma/v3/lexers"
)

// segment is a run of code of one token type.
type segment struct {
	tokenType chroma.TokenType
	text      string
}

// tokenize splits source into lines of segments with the lexer for
// language, or into plain lines when no lexer knows it or the lexer fails.
func tokenize(source string, language string) (lines [][]segment) {
	source = strings.TrimRight(strings.ReplaceAll(source, "\r\n", "\n"), "\n")
	lexer := lexers.Get(language)
	if lexer == nil {
		return plainLines(source)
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
		for index, text := range strings.Split(token.Value, "\n") {
			if index > 0 {
				lines = append(lines, nil)
			}
			if text != "" {
				lines[len(lines)-1] = append(lines[len(lines)-1], segment{tokenType: token.Type, text: text})
			}
		}
	}
	// A lexer may end the code with a newline of its own.
	if len(lines) > 1 && len(lines[len(lines)-1]) == 0 {
		lines = lines[:len(lines)-1]
	}
	return lines
}

// plainLines splits source into lines of plain text.
func plainLines(source string) [][]segment {
	var lines [][]segment
	for text := range strings.SplitSeq(source, "\n") {
		lines = append(lines, []segment{{tokenType: chroma.Text, text: text}})
	}
	return lines
}
