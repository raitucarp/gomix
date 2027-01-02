package gomix

import (
	"bytes"
	"io"

	"github.com/tdewolff/minify/v2"
	"github.com/tdewolff/minify/v2/svg"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/xml"
)

// minifyInlineDrawing minifies a drawing inside a page as the SVG minifier
// does, and then leaves off the quotes of the attribute values HTML reads
// as well without them, as the HTML minifier does for the rest of the page.
// A drawing in a file of its own is XML, which needs its quotes, so the
// sprites keep theirs.
func minifyInlineDrawing(minifier *minify.M, out io.Writer, in io.Reader, parameters map[string]string) error {
	var minified bytes.Buffer
	if err := svg.Minify(minifier, &minified, in, parameters); err != nil {
		return err
	}
	_, err := out.Write(unquoteAttributes(minified.Bytes()))
	return err
}

// unquoteAttributes writes markup with the quotes of its attribute values
// left off where HTML allows it, and an empty value as the attribute's name
// alone. An element closing itself after an unquoted value gets a space
// before its slash, which would otherwise end the value. Markup it cannot
// read is returned as it is.
func unquoteAttributes(markup []byte) []byte {
	lexer := xml.NewLexer(parse.NewInputBytes(bytes.Clone(markup)))
	var out bytes.Buffer
	out.Grow(len(markup))
	unquotedLast := false
	for {
		tokenType, data := lexer.Next()
		switch tokenType {
		case xml.ErrorToken:
			if lexer.Err() == io.EOF {
				return out.Bytes()
			}
			return markup
		case xml.AttributeToken:
			out.WriteByte(' ')
			out.Write(lexer.Text())
			value := lexer.AttrVal()
			unquotedLast = false
			if len(value) < 2 || (value[0] != '"' && value[0] != '\'') {
				if value != nil {
					out.WriteByte('=')
					out.Write(value)
				}
				continue
			}
			inner := value[1 : len(value)-1]
			switch {
			case len(inner) == 0:
			case readsUnquoted(inner):
				out.WriteByte('=')
				out.Write(inner)
				unquotedLast = true
			default:
				out.WriteByte('=')
				out.Write(value)
			}
		case xml.StartTagCloseVoidToken:
			if unquotedLast {
				out.WriteByte(' ')
			}
			out.Write(data)
			unquotedLast = false
		default:
			out.Write(data)
			unquotedLast = false
		}
	}
}

// readsUnquoted reports whether HTML reads value whole without quotes: it
// holds none of the characters that would end it or that HTML forbids in
// an unquoted value.
func readsUnquoted(value []byte) bool {
	return bytes.IndexAny(value, " \t\n\r\f\"'=<>`") < 0
}
