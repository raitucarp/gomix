package testimonial

import (
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"

	"strings"
	"testing"
)

func review() *RootComponent {
	return Root(
		Quote(element.Text("It gave our team its Mondays back.")),
		Author(
			Role(element.Text("Head of engineering")),
			element.Span(element.Text("avatar")),
			Name(element.Text("Ada Lovelace")),
		),
	)
}

func TestTestimonialIsAFigure(t *testing.T) {
	html := review().Element().Render()
	for _, want := range []string{
		"<figure", "<blockquote", "gomix-testimonial__quote", "<figcaption", "gomix-testimonial__author",
		"<cite", "gomix-testimonial__name", "gomix-testimonial__role", `data-variant="outline"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("testimonial lacks %s:\n%s", want, html)
		}
	}
}

// The avatar comes first, then the name above the role, whatever the
// order given.
func TestAuthorOrdersItsParts(t *testing.T) {
	html := review().Element().Render()
	avatar, name, role := strings.Index(html, "avatar"), strings.Index(html, "Ada Lovelace"), strings.Index(html, "Head of engineering")
	if !(avatar < name && name > 0 && role > 0) {
		t.Errorf("the avatar is not first:\n%s", html)
	}
	if !strings.Contains(html, "gomix-testimonial__details") {
		t.Error("the name and role are not grouped")
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	if long, short := review().Variant(Subtle).Element().Render(), review().VariantSubtle().Element().Render(); long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	for _, rule := range recipe.CSS(theme.Default) {
		if strings.Contains(rule, "pxpx") || strings.Contains(rule, "%!") || strings.Contains(rule, ":;") {
			t.Errorf("malformed rule %q", rule)
		}
	}
}
