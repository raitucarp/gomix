package element

import (
	"strings"
	"testing"

	"golang.org/x/net/html"
)

// renderedBothWays parses source quickly and fully, and renders each tree.
func renderedBothWays(t *testing.T, source string) (quick string, quickParsed bool, full string) {
	t.Helper()
	quickNode, quickParsed := parseSvgQuickly(source)
	fullNode, err := parseSvgFully(source)
	if err != nil {
		t.Fatal(err)
	}
	var quickHtml, fullHtml strings.Builder
	if quickParsed {
		html.Render(&quickHtml, quickNode)
	}
	html.Render(&fullHtml, fullNode)
	return quickHtml.String(), quickParsed, fullHtml.String()
}

func TestQuickSvgParseMatchesTheFullParser(t *testing.T) {
	sources := map[string]string{
		"xml declaration": `<?xml version="1.0" standalone="no"?>` + "\r\n" + `<svg viewBox="0 0 24 24"><path d="M0 0h24"/></svg>`,
		"renamed names":   `<svg VIEWBOX="0 0 1 1" fillRule="evenodd"><clippath id="c"><rect/></clippath><linearGradient gradientunits="userSpaceOnUse"/></svg>`,
		"xlink":           `<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink"><use xlink:href="#a"/></svg>`,
		"title and style": `<svg><title>A &amp; B</title><style>.a{fill:red}</style><!-- note --><g><![CDATA[x<y]]></g></svg>`,
		"loose end tags":  `<svg><g><path></svg>`,
		"entities":        `<svg aria-label="&quot;x&quot;">&nbsp;&#169;</svg>`,
	}
	for name, source := range sources {
		t.Run(name, func(t *testing.T) {
			quick, quickParsed, full := renderedBothWays(t, source)
			if !quickParsed {
				t.Fatalf("expected a quick parse of %s", source)
			}
			if quick != full {
				t.Errorf("quick parse differs\nquick: %s\nfull:  %s", quick, full)
			}
		})
	}
}

func TestQuickSvgParseLeavesHtmlToTheFullParser(t *testing.T) {
	sources := map[string]string{
		"tag before":     `<p><svg></svg>`,
		"second svg":     `<svg></svg><svg></svg>`,
		"html in title":  `<svg><title><b>bold</b></title></svg>`,
		"foreign object": `<svg><foreignObject><div>x</div></foreignObject></svg>`,
		"stray end tag":  `<svg></div></svg>`,
		"no svg":         `<!-- nothing -->`,
		"end tag before": `</p><svg></svg>`,
	}
	for name, source := range sources {
		t.Run(name, func(t *testing.T) {
			if _, quickParsed := parseSvgQuickly(source); quickParsed {
				t.Errorf("expected the full parser to handle %s", source)
			}
		})
	}
}

func TestSvgStringDropsTheRootClass(t *testing.T) {
	icon, err := SvgString(`<svg class="icon" viewBox="0 0 1 1"><path class="keep"/></svg>`)
	if err != nil {
		t.Fatal(err)
	}
	if got := icon.Render(); got != `<svg viewBox="0 0 1 1"><path class="keep"></path></svg>` {
		t.Errorf("got %s", got)
	}
}
