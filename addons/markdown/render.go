package markdown

import (
	"bytes"
	"io"
	"strings"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/prose"
	"github.com/raitucarp/gomix/element"
	emoji "github.com/yuin/goldmark-emoji/v2"
	"github.com/yuin/goldmark/v2/ast"
	"github.com/yuin/goldmark/v2/extension"
	"github.com/yuin/goldmark/v2/parser"
	goldmarkhtml "github.com/yuin/goldmark/v2/renderer/html"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// render reads Markdown source with the settings and returns the elements
// it makes, in prose unless the settings are bare.
func render(source string, chosen settings) *element.HtmlElement {
	chosen = chosen.extensions()
	var written bytes.Buffer
	if err := newConverter(chosen).convert([]byte(source), &written); err != nil {
		written.Reset()
		written.WriteString(html.EscapeString(source))
	}
	nodes, err := html.ParseFragment(strings.NewReader(written.String()), &html.Node{Type: html.ElementNode, Data: "body", DataAtom: atom.Body})
	if err != nil {
		nodes = []*html.Node{{Type: html.TextNode, Data: source}}
	}
	children := make([]components.IsComponent, 0, len(nodes))
	tree := treeConverter{settings: chosen}
	for _, node := range nodes {
		children = append(children, element.CreateElementByNode(tree.convert(node)))
	}
	if chosen.bare {
		holder := element.Div().Element()
		for _, child := range children {
			holder.Children(child.Element())
		}
		return holder
	}
	return prose.Root(children...).Element()
}

// converter is goldmark's parser and HTML renderer, set up for the
// settings. Raw HTML always goes through rawHTMLRenderer, which keeps
// registered tags and, if allowed, everything else.
type converter struct {
	parser   parser.Parser
	renderer goldmarkhtml.Renderer
}

// newConverter sets goldmark up for the settings.
func newConverter(chosen settings) converter {
	var parserExtensions []parser.Extension
	var rendererExtensions []goldmarkhtml.Extension
	if chosen.flavour != FlavourCommonMark {
		parserExtensions = append(parserExtensions, extension.NewGFMParser())
		rendererExtensions = append(rendererExtensions, extension.NewGFMHTMLRenderer())
	}
	if chosen.footnotes {
		parserExtensions = append(parserExtensions, extension.NewFootnoteParser())
		rendererExtensions = append(rendererExtensions, extension.NewFootnoteHTMLRenderer())
	}
	if chosen.definitionLists {
		parserExtensions = append(parserExtensions, extension.NewDefinitionListParser())
		rendererExtensions = append(rendererExtensions, extension.NewDefinitionListHTMLRenderer())
	}
	if chosen.typographer {
		parserExtensions = append(parserExtensions, extension.NewTypographerParser())
	}
	if chosen.emoji {
		parserExtensions = append(parserExtensions, emoji.NewParser())
		rendererExtensions = append(rendererExtensions, emoji.NewHTMLRenderer())
	}
	parserOptions := []parser.Option{parser.WithExtensions(parserExtensions...)}
	if chosen.headingIds {
		parserOptions = append(parserOptions, parser.WithAutoHeadingID())
	}
	raw := rawHTMLRenderer{settings: chosen}
	rendererOptions := []goldmarkhtml.Option{
		goldmarkhtml.WithExtensions(rendererExtensions...),
		goldmarkhtml.WithNodeRenderers(map[ast.NodeKind]goldmarkhtml.NodeRenderer{
			ast.KindHTMLBlock: goldmarkhtml.NodeRendererFunc(raw.block),
			ast.KindRawHTML:   goldmarkhtml.NodeRendererFunc(raw.inline),
		}),
	}
	if chosen.hardWraps {
		rendererOptions = append(rendererOptions, goldmarkhtml.WithHardWraps())
	}
	return converter{
		parser:   parser.New(parserOptions...),
		renderer: goldmarkhtml.New(rendererOptions...),
	}
}

// convert writes the HTML of Markdown source.
func (goldmark converter) convert(source []byte, written io.Writer) error {
	return goldmark.renderer.Render(written, source, goldmark.parser.Parse(source))
}
