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
		{Meta().PropertyTitle().Content("Bread"), `property="og:title"`},
		{Meta().NameTwitterCard().Content("summary"), `name="twitter:card"`},
		{Link().RelCanonical().Href("https://example.com/"), `rel="canonical"`},
		{Link().RelAlternate().Title("News"), `title="News"`},
		{Script().TypeStructuredData(), `type="application/ld+json"`},
	} {
		if got := test.element.Element().Render(); !strings.Contains(got, test.want) {
			t.Errorf("%s lacks %s", got, test.want)
		}
	}
}
