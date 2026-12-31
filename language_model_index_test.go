package gomix

import (
	"testing"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

func TestLanguageModelIndex(t *testing.T) {
	app := newApplication(Name("Bakery"), Web(
		SiteAddress("https://bakery.example"),
		LanguageModelIndex(LanguageModelIndexSettings{
			Summary: "Bread, baked daily.",
			Details: "Recipes come with weights in grams.",
			Sections: []LanguageModelSection{
				{Title: "Recipes", Links: []LanguageModelLink{{Title: "Rye", Address: "/rye", Description: "Rye bread, step by step."}}},
				{Title: "Optional", Links: []LanguageModelLink{{Title: "History", Address: "/history"}}},
			},
		}),
		PageAt("/", PageComponent(func(*Page) components.IsComponent { return element.P(element.Text("home")) })),
	))
	want := "# Bakery\n\n> Bread, baked daily.\n\nRecipes come with weights in grams.\n\n" +
		"## Recipes\n\n- [Rye](https://bakery.example/rye/): Rye bread, step by step.\n\n" +
		"## Optional\n\n- [History](https://bakery.example/history/)\n"
	if got := get(t, app.getMuxRouter(), "/llms.txt").Body.String(); got != want {
		t.Errorf("llms.txt =\n%s\nwant\n%s", got, want)
	}
}
