package markdown

import (
	"strings"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/util"
	"golang.org/x/net/html"
)

// rawHTMLRenderer writes the raw HTML of Markdown source, only if the
// settings allow HTML.
type rawHTMLRenderer struct {
	settings settings
}

// RegisterFuncs renders raw HTML blocks and raw inline HTML.
func (writer *rawHTMLRenderer) RegisterFuncs(registerer renderer.NodeRendererFuncRegisterer) {
	registerer.Register(ast.KindHTMLBlock, writer.block)
	registerer.Register(ast.KindRawHTML, writer.inline)
}

// block writes a raw HTML block, which may span lines.
func (writer *rawHTMLRenderer) block(w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	block := node.(*ast.HTMLBlock)
	var raw strings.Builder
	if entering {
		for index := range block.Lines().Len() {
			line := block.Lines().At(index)
			raw.Write(line.Value(source))
		}
	} else if block.HasClosure() {
		raw.Write(block.ClosureLine.Value(source))
	}
	_, _ = w.WriteString(writer.filter(raw.String()))
	return ast.WalkContinue, nil
}

// inline writes a tag written inside a paragraph.
func (writer *rawHTMLRenderer) inline(w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkSkipChildren, nil
	}
	segments := node.(*ast.RawHTML).Segments
	var raw strings.Builder
	for index := range segments.Len() {
		segment := segments.At(index)
		raw.Write(segment.Value(source))
	}
	_, _ = w.WriteString(writer.filter(raw.String()))
	return ast.WalkSkipChildren, nil
}

// rawTextElements hold text that is code or markup, such as a script, so
// their text is left out with them.
var rawTextElements = map[string]bool{"script": true, "style": true, "textarea": true, "title": true, "iframe": true, "noscript": true, "xmp": true}

// filter keeps the text of raw HTML and leaves out its tags, comments and
// the text of scripts, unless HTML is allowed, when all of it is kept.
func (writer *rawHTMLRenderer) filter(raw string) string {
	var kept strings.Builder
	tokenizer := html.NewTokenizer(strings.NewReader(raw))
	skipping := ""
	for {
		kind := tokenizer.Next()
		if kind == html.ErrorToken {
			return kept.String()
		}
		if writer.settings.allowHTML {
			kept.Write(tokenizer.Raw())
			continue
		}
		token := tokenizer.Token()
		switch kind {
		case html.TextToken:
			if skipping == "" {
				kept.WriteString(html.EscapeString(token.Data))
			}
		case html.StartTagToken:
			if rawTextElements[token.Data] {
				skipping = token.Data
			}
		case html.EndTagToken:
			if token.Data == skipping {
				skipping = ""
			}
		}
	}
}
