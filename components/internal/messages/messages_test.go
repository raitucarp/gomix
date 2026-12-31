package messages

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/raitucarp/gomix/i18n"
)

// Every language the components speak has every message.
func TestEveryLanguageHasEveryMessage(t *testing.T) {
	catalog := Messages.Catalog()
	if got := len(catalog.Languages()); got < 40 {
		t.Errorf("the components speak %d languages, want at least 40", got)
	}
	for _, language := range catalog.Languages() {
		if missing := catalog.Missing(language); len(missing) > 0 {
			t.Errorf("%s lacks %v", language, missing)
		}
	}
}

// A message with plural forms has, in every language, a form for each
// category the language takes for a whole number.
func TestPluralMessagesHaveEveryFormTheirLanguageUses(t *testing.T) {
	source := readCatalogFile(t, "en")
	for _, language := range Messages.Catalog().Languages() {
		translated := readCatalogFile(t, string(language))
		for key, original := range source {
			if !strings.HasPrefix(strings.TrimSpace(string(original)), "{") {
				continue
			}
			var forms map[i18n.PluralCategory]string
			if err := json.Unmarshal(translated[key], &forms); err != nil {
				t.Errorf("%s: %s has no plural forms: %v", language, key, err)
				continue
			}
			for count := 0; count <= 1000; count++ {
				if category := language.Plural(count); forms[category] == "" {
					t.Errorf("%s: %s has no %s form, which %d takes", language, key, category, count)
					break
				}
			}
		}
	}
}

func readCatalogFile(t *testing.T, language string) map[string]json.RawMessage {
	t.Helper()
	contents, err := os.ReadFile(filepath.Join("catalog", language+".json"))
	if err != nil {
		t.Fatal(err)
	}
	var messages map[string]json.RawMessage
	if err := json.Unmarshal(contents, &messages); err != nil {
		t.Fatalf("%s.json: %v", language, err)
	}
	return messages
}
