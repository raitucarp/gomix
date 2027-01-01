package markdown

import (
	"bytes"
	"strings"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/prose"
	"github.com/raitucarp/gomix/element"
	"github.com/yuin/goldmark"
	emoji "github.com/yuin/goldmark-emoji"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	goldmarkhtml "github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/util"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// render reads Markdown source with the settings and returns the elements
// it makes, in prose unless the settings are bare.
func render(source string, chosen settings) *element.HtmlElement {
	chosen = chosen.extensions()
	var written bytes.Buffer
	if err := converter(chosen).Convert([]byte(source), &written); err != nil {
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

// converter is goldmark set up for the settings. Raw HTML always goes
// through rawHTMLRenderer, which keeps registered tags and, if allowed,
// everything else.
func converter(chosen settings) goldmark.Markdown {
	var extensions []goldmark.Extender
	if chosen.flavour != FlavourCommonMark {
		extensions = append(extensions, extension.GFM)
	}
	if chosen.footnotes {
		extensions = append(extensions, extension.Footnote)
	}
	if chosen.definitionLists {
		extensions = append(extensions, extension.DefinitionList)
	}
	if chosen.typographer {
		extensions = append(extensions, extension.Typographer)
	}
	if chosen.emoji {
		extensions = append(extensions, emoji.Emoji)
	}
	var parserOptions []parser.Option
	if chosen.headingIds {
		parserOptions = append(parserOptions, parser.WithAutoHeadingID())
	}
	rendererOptions := []renderer.Option{
		renderer.WithNodeRenderers(util.Prioritized(&rawHTMLRenderer{settings: chosen}, 100)),
	}
	if chosen.hardWraps {
		rendererOptions = append(rendererOptions, goldmarkhtml.WithHardWraps())
	}
	return goldmark.New(
		goldmark.WithExtensions(extensions...),
		goldmark.WithParserOptions(parserOptions...),
		goldmark.WithRendererOptions(rendererOptions...),
	)
}
