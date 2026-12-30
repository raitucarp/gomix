package markdown

import (
	"strings"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/util"
	"golang.org/x/net/html"
)

// rawHTMLRenderer writes the raw HTML of Markdown source: the tags
// registered as components, and the rest only if the settings allow HTML.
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

// filter keeps the registered tags of raw HTML, each written so the HTML
// parser reads it whole: a self-closing tag gets an end tag, since only
// void elements close themselves. Other tags, comments and the text of
// scripts are left out, unless HTML is allowed, when all of it is kept.
func (writer *rawHTMLRenderer) filter(raw string) string {
	var kept strings.Builder
	tokenizer := html.NewTokenizer(strings.NewReader(raw))
	skipping := ""
	for {
		kind := tokenizer.Next()
		if kind == html.ErrorToken {
			return kept.String()
		}
		raw := string(tokenizer.Raw())
		token := tokenizer.Token()
		_, registered := writer.settings.tags[token.Data]
		if writer.settings.allowHTML && !(registered && kind == html.SelfClosingTagToken) {
			kept.WriteString(raw)
			continue
		}
		switch kind {
		case html.TextToken:
			if skipping == "" {
				kept.WriteString(html.EscapeString(token.Data))
			}
		case html.StartTagToken, html.SelfClosingTagToken:
			if registered {
				token.Type = html.StartTagToken
				kept.WriteString(token.String())
				if kind == html.SelfClosingTagToken {
					kept.WriteString("</" + token.Data + ">")
				}
			} else if rawTextElements[token.Data] && kind == html.StartTagToken {
				skipping = token.Data
			}
		case html.EndTagToken:
			if registered {
				kept.WriteString(token.String())
			} else if token.Data == skipping {
				skipping = ""
			}
		}
	}
}
