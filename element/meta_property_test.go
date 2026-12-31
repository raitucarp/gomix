package element

import (
	"strings"
	"testing"
)

func TestSearchAndPreviewTags(t *testing.T) {
	for _, test := range []struct {
		element IsHeadElement
		want    string
	}{
		{Meta().Property(MetaPropertyTitle).Content("Bread"), `property="og:title"`},
		{Meta().Name(MetaNameTwitterCard).Content("summary"), `name="twitter:card"`},
		{Link().Rel(RelCanonical).Href("https://example.com/"), `rel="canonical"`},
		{Link().Rel(RelAlternate).Title("News"), `title="News"`},
		{Script().TypeOf(ScriptTypeStructuredData), `type="application/ld+json"`},
	} {
		if got := test.element.Element().Render(); !strings.Contains(got, test.want) {
			t.Errorf("%s lacks %s", got, test.want)
		}
	}
}
