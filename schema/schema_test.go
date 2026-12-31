package schema

import (
	"encoding/json"
	"testing"
	"time"
)

// decoded reads a document back, for checking.
func decoded(t *testing.T, things ...Thing) map[string]any {
	t.Helper()
	data, err := Document(things...)
	if err != nil {
		t.Fatal(err)
	}
	var document map[string]any
	if err := json.Unmarshal(data, &document); err != nil {
		t.Fatalf("%s: %v", data, err)
	}
	return document
}

func TestOneThingIsADocument(t *testing.T) {
	publisher := &Organization{Name: "Bakery", Address: "https://bakery.example"}
	document := decoded(t, WebSite{Name: "Bakery", Address: "https://bakery.example/", Publisher: publisher})
	if document["@context"] != "https://schema.org" || document["@type"] != "WebSite" || document["name"] != "Bakery" {
		t.Errorf("document = %v", document)
	}
	if nested := document["publisher"].(map[string]any); nested["@type"] != "Organization" {
		t.Errorf("a nested thing lost its type: %v", nested)
	}
	if _, found := document["description"]; found {
		t.Errorf("an empty field was written: %v", document)
	}
}

func TestSeveralThingsAreAGraph(t *testing.T) {
	document := decoded(t,
		Breadcrumbs(Step("Home", "https://bakery.example/"), Step("Rye", "")),
		TechArticle{Headline: "Rye", Modified: time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)},
	)
	graph := document["@graph"].([]any)
	if len(graph) != 2 {
		t.Fatalf("graph = %v", graph)
	}
	crumbs := graph[0].(map[string]any)["itemListElement"].([]any)
	second := crumbs[1].(map[string]any)
	if second["position"] != float64(2) || second["@type"] != "ListItem" {
		t.Errorf("second step = %v", second)
	}
	if _, found := second["item"]; found {
		t.Errorf("the last step wrote an empty address: %v", second)
	}
	if graph[1].(map[string]any)["dateModified"] != "2026-12-31T00:00:00Z" {
		t.Errorf("article = %v", graph[1])
	}
}
