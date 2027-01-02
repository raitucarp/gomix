package highlight

import (
	"strings"
	"sync"
	"sync/atomic"

	"github.com/alecthomas/chroma/v3"
	"github.com/alecthomas/chroma/v3/lexers"
)

// segment is a run of code of one token type.
type segment struct {
	tokenType chroma.TokenType
	text      string
}

// tokenizedSource is code and the language it is written in.
type tokenizedSource struct {
	source, language string
}

// tokenized are the lines of the code tokenized so far, by code: a site
// shows the same code in every language it is written in, and the lexer
// costs more than the rest of highlighting. Callers only read the lines.
var tokenized sync.Map

// tokenizedCount is how many codes tokenized holds. A server that
// highlights what its readers write sees new code without end, so past
// tokenizedLimit codes are tokenized each time and not kept.
var tokenizedCount atomic.Int64

// tokenizedLimit is the most codes tokenized keeps, more than the code
// samples of a large documentation site.
const tokenizedLimit = 16384

// tokenize splits source into lines of segments with the lexer for
// language, or into plain lines when no lexer knows it or the lexer fails.
// Each code is tokenized once, up to tokenizedLimit codes.
func tokenize(source string, language string) [][]segment {
	key := tokenizedSource{source: source, language: language}
	if lines, found := tokenized.Load(key); found {
		return lines.([][]segment)
	}
	lines := tokenizeOnce(source, language)
	if tokenizedCount.Load() < tokenizedLimit {
		if _, loaded := tokenized.LoadOrStore(key, lines); !loaded {
			tokenizedCount.Add(1)
		}
	}
	return lines
}

// tokenizeOnce splits source into lines as tokenize does, with the lexer.
func tokenizeOnce(source string, language string) (lines [][]segment) {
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
