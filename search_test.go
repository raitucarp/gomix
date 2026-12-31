package gomix

import (
	"encoding/xml"
	"strings"
	"testing"
	"time"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/schema"
)

// bakery is an app with every search and preview feature on.
func bakery() *Application {
	content := func(text string) AppParam {
		return PageComponent(func(*Page) components.IsComponent { return element.P(element.Text(text)) })
	}
	modified := time.Date(2026, 12, 30, 9, 0, 0, 0, time.UTC)
	return newApplication(
		Name("Bakery"),
		Web(
			SiteAddress("https://bakery.example/"),
			TitleTemplate("{title} | Bakery"),
			Description("Bread, baked daily."),
			SocialImage("/card.jpg", 1200, 630, "A loaf on a board"),
			Sitemap(),
			Robots(RobotsDisallow("/private/"), RobotsDisallowFragments()),
			FragmentAt("/code/rye/", FragmentComponent(func(*Fragment) components.IsComponent { return element.P(element.Text("code")) })),
			FragmentAt("/rye/reviews/", FragmentComponent(func(*Fragment) components.IsComponent { return element.P(element.Text("reviews")) })),
			Feed(FeedSettings{Address: "/feed.xml", Title: "Bakery news", Entries: func() []FeedEntry {
				return []FeedEntry{
					{Title: "Old", Address: "/old", Updated: modified.Add(-48 * time.Hour)},
					{Title: "Rye", Address: "/rye", Summary: "Rye bread.", Updated: modified},
				}
			}}),
			PageAt("/", PageTitle("Home"), content("home"), PageModified(modified),
				PageStructuredData(schema.WebSite{Name: "Bakery", Address: "https://bakery.example/"})),
			PageAt("/rye", PageTitle("Rye"), PageDescription("Rye bread, step by step."), PageModified(modified), content("rye")),
			PageAt("/draft", PageTitle("Draft"), PageNoIndex(), content("draft")),
		),
	)
}

func TestPagesDescribeThemselvesForSearchAndPreviews(t *testing.T) {
	router := bakery().getMuxRouter()
	rye := get(t, router, "/rye").Body.String()
	for _, want := range []string{
		`rel=canonical href=https://bakery.example/rye/`,
		`<meta name=robots content="max-image-preview:large">`,
		`<meta property="og:type" content="article">`,
		`<meta property="og:title" content="Rye">`,
		`<meta property="og:url" content="https://bakery.example/rye/">`,
		`<meta property="og:site_name" content="Bakery">`,
		`<meta property="og:image" content="https://bakery.example/card.jpg">`,
		`<meta property="article:modified_time" content="2026-12-30T09:00:00Z">`,
		`<meta name=twitter:card content="summary_large_image">`,
		`rel=alternate type=application/atom+xml title="Bakery news" href=/feed.xml`,
	} {
		if !strings.Contains(rye, want) {
			t.Errorf("the rye page misses %s in:\n%.2500s", want, rye)
		}
	}

	draft := get(t, router, "/draft").Body.String()
	if !strings.Contains(draft, `<meta name=robots content="noindex">`) || strings.Contains(draft, "canonical") {
		t.Errorf("a page kept out of results must say noindex and name no canonical address:\n%.1500s", draft)
	}

	home := get(t, router, "/").Body.String()
	if !strings.Contains(home, `type=application/ld+json`) || !strings.Contains(home, `"@type":"WebSite"`) {
		t.Errorf("the home page misses its structured data:\n%.2500s", home)
	}
	if !strings.Contains(home, `<meta property="og:type" content="website">`) || strings.Contains(home, "article:modified_time") {
		t.Error("the home page must preview as a website, dated or not")
	}
	if !strings.Contains(get(t, router, "/draft").Body.String(), `<meta property="og:type" content="website">`) {
		t.Error("a page with no date must preview as a website")
	}

	missing := get(t, router, "/no-such-page").Body.String()
	if !strings.Contains(missing, `content="noindex"`) {
		t.Error("the missing page must keep out of search results")
	}
}

func TestSitemapListsIndexedPages(t *testing.T) {
	sitemap := get(t, bakery().getMuxRouter(), "/sitemap.xml").Body.String()
	var list sitemapList
	if err := xml.Unmarshal([]byte(sitemap), &list); err != nil {
		t.Fatalf("%v in:\n%s", err, sitemap)
	}
	modified := map[string]string{}
	for _, entry := range list.Entries {
		modified[entry.Address] = entry.Modified
	}
	if modified["https://bakery.example/"] != "2026-12-30T09:00:00Z" {
		t.Errorf("the home page lacks its date: %v", modified)
	}
	if modified["https://bakery.example/rye/"] != "2026-12-30T09:00:00Z" {
		t.Errorf("the rye page lacks its date: %v", modified)
	}
	if _, found := modified["https://bakery.example/draft/"]; found {
		t.Error("a page kept out of results is in the sitemap")
	}
}

func TestRobotsAndFeed(t *testing.T) {
	router := bakery().getMuxRouter()
	robots := get(t, router, "/robots.txt").Body.String()
	if robots != "User-agent: *\nDisallow: /private/\nDisallow: /code/\nDisallow: /rye/reviews/\n\nSitemap: https://bakery.example/sitemap.xml\n" {
		t.Errorf("robots.txt =\n%s", robots)
	}
	feed := get(t, router, "/feed.xml").Body.String()
	var parsed atomFeed
	if err := xml.Unmarshal([]byte(feed), &parsed); err != nil {
		t.Fatalf("%v in:\n%s", err, feed)
	}
	if len(parsed.Entries) != 2 || parsed.Entries[0].Title != "Rye" || parsed.Updated != "2026-12-30T09:00:00Z" {
		t.Errorf("the feed must hold both entries, newest first, and date itself by the newest:\n%s", feed)
	}
	if parsed.Entries[0].Id != "https://bakery.example/rye/" {
		t.Errorf("entry id = %q", parsed.Entries[0].Id)
	}
}

func TestPageCardsPictureEachIndexedPage(t *testing.T) {
	var drawn []PageCard
	app := newApplication(Name("Bakery"), Web(
		SiteAddress("https://bakery.example"),
		PageCards(PageCardSettings{Folder: "/cards/", Width: 1200, Height: 630, Format: PicturePng, Draw: func(card PageCard) ([]byte, error) {
			drawn = append(drawn, card)
			return []byte("picture of " + card.Title), nil
		}}),
		PageAt("/", PageTitle("Home"), PageComponent(func(*Page) components.IsComponent { return element.P(element.Text("home")) })),
		PageAt("/rye", PageTitle("Rye"), PageComponent(func(*Page) components.IsComponent { return element.P(element.Text("rye")) })),
		PageAt("/own", PageTitle("Own"), PageSocialImage("/own.png", 1200, 630, "Its own"),
			PageComponent(func(*Page) components.IsComponent { return element.P(element.Text("own")) })),
		PageAt("/draft", PageTitle("Draft"), PageNoIndex(), PageComponent(func(*Page) components.IsComponent { return element.P(element.Text("draft")) })),
	))
	router := app.getMuxRouter()
	rye := get(t, router, "/rye").Body.String()
	if !strings.Contains(rye, `<meta property="og:image" content="https://bakery.example/cards/rye.png">`) {
		t.Errorf("the rye page names no card of its own:\n%.2000s", rye)
	}
	if !strings.Contains(get(t, router, "/").Body.String(), `content="https://bakery.example/cards/home.png"`) {
		t.Error("the home page's card must be named home")
	}
	if body := get(t, router, "/cards/rye.png").Body.String(); body != "picture of Rye" {
		t.Errorf("the rye card is %q", body)
	}
	if !strings.Contains(get(t, router, "/own").Body.String(), `content="https://bakery.example/own.png"`) {
		t.Error("a page's own picture must win over a card")
	}
	if get(t, router, "/cards/draft.png").Code == 200 || get(t, router, "/cards/own.png").Code == 200 {
		t.Error("a page kept out of results, or with its own picture, got a card")
	}
}
