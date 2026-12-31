package markdown

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/element"
)

// markupOf renders a Markdown component to HTML.
func markupOf(markdown *MarkdownComponent) string {
	return markdown.Element().Render()
}

// expect fails the test unless markup holds each wanted piece.
func expect(t *testing.T, markup string, wanted ...string) {
	t.Helper()
	for _, want := range wanted {
		if !strings.Contains(markup, want) {
			t.Errorf("markup:\n%s\nwant it to contain %q", markup, want)
		}
	}
}

// refuse fails the test if markup holds any refused piece.
func refuse(t *testing.T, markup string, refused ...string) {
	t.Helper()
	for _, piece := range refused {
		if strings.Contains(markup, piece) {
			t.Errorf("markup:\n%s\nwant it not to contain %q", markup, piece)
		}
	}
}

// badgeComponent stands in for a component a tag registers.
type badgeComponent struct {
	element *element.HtmlElement
}

func badge(children ...element.IsElement) *badgeComponent {
	holder := element.Span().Element()
	for _, child := range children {
		holder.Children(child.Element())
	}
	holder.AddAttribute("data-scope", "badge")
	return &badgeComponent{element: holder}
}

func (component *badgeComponent) VariantSolid() *badgeComponent {
	component.element.AddAttribute("data-variant", "solid")
	return component
}

func (component *badgeComponent) Closable() *badgeComponent {
	component.element.AddAttribute("data-closable", "")
	return component
}

func (component *badgeComponent) Count(count int) *badgeComponent {
	component.element.AddAttribute("data-count", strings.Repeat("|", count))
	return component
}

func (component *badgeComponent) Element() *element.HtmlElement { return component.element }

func TestGitHubFlavour(t *testing.T) {
	markup := markupOf(Markdown("# Harbour\n\n| Ferry | Leaves |\n| --- | --- |\n| Ryde | 06:20 |\n\n~~Cancelled~~ and - [x] packed\n\n- [ ] flares\n\nSee https://example.com :tada:"))
	expect(t, markup, `<h1 id="harbour">`, "<table>", "<td>Ryde</td>", "<del>Cancelled</del>", `type="checkbox"`, `<a href="https://example.com">`, "🎉", `data-scope="prose"`)
}

func TestCommonMarkFlavour(t *testing.T) {
	markup := markupOf(Markdown("| Ferry |\n| --- |\n\n~~no~~").FlavourCommonMark())
	refuse(t, markup, "<table>", "<del>")
}

func TestExtraFlavour(t *testing.T) {
	markup := markupOf(Markdown("Ferry\n: A boat that crosses.\n\n\"Quoted\" -- dashed...").FlavourExtra())
	expect(t, markup, "<dl>", "<dt>Ferry</dt>", "<dd>A boat that crosses.</dd>", "“Quoted”", "–", "…")
}

func TestFootnotes(t *testing.T) {
	markup := markupOf(Markdown("Ryde[^1].\n\n[^1]: On the Isle of Wight.").FlavourCommonMark().Footnotes())
	expect(t, markup, `href="#fn:1"`, "On the Isle of Wight.")
}

func TestRawHTMLIsLeftOutUnlessAllowed(t *testing.T) {
	source := "Hello <b onclick=\"steal()\">bold</b>\n\n<script>steal()</script>\n\n[link](javascript:steal())"
	markup := markupOf(Markdown(source))
	refuse(t, markup, "<b", "onclick", "<script", "steal()", "javascript:")
	expect(t, markup, "bold")

	allowed := markupOf(Markdown("Hello <b>bold</b>").AllowHTML())
	expect(t, allowed, "<b>bold</b>")
}

func TestRegisteredTagsBecomeComponents(t *testing.T) {
	markup := markupOf(Markdown(`New <Badge variant="solid" closable count="2" onclick="steal()" data-note="kept">ferry</Badge> times`).RegisterComponents(Tag("Badge", badge)))
	expect(t, markup, `data-scope="badge"`, `data-variant="solid"`, "data-closable", `data-count="||"`, `data-note="kept"`, ">ferry</span>", " times")
	refuse(t, markup, "onclick", "<badge")
}

func TestMarkdownInsideARegisteredTag(t *testing.T) {
	markup := markupOf(Markdown("<Badge>\n\n**Bold** inside\n\n</Badge>\n\nAfter").RegisterComponents(Tag("badge", badge)))
	expect(t, markup, `data-scope="badge"`, "<strong>Bold</strong> inside", "<p>After</p>")
	if strings.Index(markup, "After") < strings.Index(markup, "</span>") {
		t.Errorf("text after the tag went inside it:\n%s", markup)
	}
}

func TestSelfClosingTagHoldsNothing(t *testing.T) {
	markup := markupOf(Markdown("Before <Badge/> after").RegisterComponents(Tag("Badge", badge)))
	expect(t, markup, `<span data-scope="badge"></span> after`)
}

func TestHTMLElementsCanBeRegistered(t *testing.T) {
	markup := markupOf(Markdown("> Quoted").RegisterComponents(Tag("blockquote", badge)))
	expect(t, markup, `data-scope="badge"`, "Quoted")
	refuse(t, markup, "<blockquote")
}

func TestPropsConstructor(t *testing.T) {
	note := func(props Props) element.IsElement {
		holder := element.Aside().Element()
		holder.AddAttribute("data-tone", props.Attributes["tone"])
		for _, child := range props.Children {
			holder.Children(child.Element())
		}
		return holder
	}
	markup := markupOf(Markdown(`<Note tone="calm">Breathe</Note>`).RegisterComponents(Tag("Note", note)))
	expect(t, markup, `<aside data-tone="calm">Breathe</aside>`)
}

func TestCodeBlocks(t *testing.T) {
	var language, source string
	markup := markupOf(Markdown("```go\nfmt.Println(\"<hi>\")\n```").CodeBlocks(func(given string, code string) element.IsElement {
		language, source = given, code
		return element.Figure(element.Text(code)).Element()
	}))
	if language != "go" || source != `fmt.Println("<hi>")` {
		t.Errorf("code block gave %q and %q", language, source)
	}
	expect(t, markup, "<figure>")
}

func TestBareLeavesOutProse(t *testing.T) {
	refuse(t, markupOf(Markdown("Plain").Bare()), `data-scope="prose"`)
}

func TestHardWraps(t *testing.T) {
	expect(t, markupOf(Markdown("one\ntwo").HardWraps()), "<br")
}

func TestTagRejectsOtherConstructors(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("a constructor taking a string was accepted")
		}
	}()
	Tag("Wrong", func(text string) element.IsElement { return element.Text(text) })
}
