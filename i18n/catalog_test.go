package i18n

import (
	"strings"
	"testing"
	"testing/fstest"
)

func files(languages map[string]string) fstest.MapFS {
	folder := fstest.MapFS{}
	for name, contents := range languages {
		folder["messages/"+name+".json"] = &fstest.MapFile{Data: []byte(contents)}
	}
	return folder
}

var sample = files(map[string]string{
	"en":    `{"Close": "Close", "PageOf": "Page {page:number} of {total:number}", "FilesChosen": {"one": "{count:number} file chosen", "other": "{count:number} files chosen"}, "Braces": "{{literal}} {name}"}`,
	"id":    `{"Close": "Tutup", "PageOf": "Halaman {page:number} dari {total:number}", "FilesChosen": {"other": "{count:number} berkas dipilih"}}`,
	"ar":    `{"FilesChosen": {"zero": "لم يُختر أي ملف", "one": "ملف واحد", "two": "ملفان", "few": "{count:number} ملفات", "many": "{count:number} ملفًا", "other": "{count:number} ملف"}}`,
	"pt":    `{"Close": "Fechar"}`,
	"pt-BR": `{"PageOf": "Página {page:number} de {total:number}"}`,
})

func load(t *testing.T) *Catalog {
	t.Helper()
	catalog, err := Load("sample", sample, "messages", English)
	if err != nil {
		t.Fatal(err)
	}
	return catalog
}

// A phrase says itself in each language, with its plural form, and falls
// back from pt-BR to pt to the source language.
func TestPhrasesSayThemselvesInEachLanguage(t *testing.T) {
	catalog := load(t)
	chosen := func(count int) Phrase { return catalog.Phrase("FilesChosen", Number("count", count)) }
	for _, test := range []struct {
		phrase   Phrase
		language Language
		want     string
	}{
		{catalog.Phrase("Close"), Indonesian, "Tutup"},
		{catalog.Phrase("PageOf", Number("page", 2), Number("total", 9)), Indonesian, "Halaman 2 dari 9"},
		{chosen(1), English, "1 file chosen"},
		{chosen(3), English, "3 files chosen"},
		{chosen(1), Indonesian, "1 berkas dipilih"},
		{chosen(0), Arabic, "لم يُختر أي ملف"},
		{chosen(2), Arabic, "ملفان"},
		{chosen(11), Arabic, "11 ملفًا"},
		{catalog.Phrase("Close"), PortugueseBrazil, "Fechar"},
		{catalog.Phrase("PageOf", Number("page", 1), Number("total", 2)), PortugueseBrazil, "Página 1 de 2"},
		{catalog.Phrase("Close"), Japanese, "Close"},
		{catalog.Phrase("Braces", Text("name", "x")), English, "{literal} x"},
	} {
		if got := test.phrase.In(test.language); got != test.want {
			t.Errorf("%s in %s: got %q, want %q", test.phrase.key, test.language, got, test.want)
		}
	}
	if got := catalog.Phrase("Close").String(); got != "Close" {
		t.Errorf("String: got %q", got)
	}
}

// A phrase written into a page and read back says the same.
func TestPhrasesSurviveEncoding(t *testing.T) {
	catalog := load(t)
	phrase := catalog.Phrase("PageOf", Number("page", 3), Number("total", 7))
	decoded, ok := Decode(phrase.Encode())
	if !ok || decoded.In(Indonesian) != "Halaman 3 dari 7" {
		t.Errorf("decoded %v, %q", ok, decoded.In(Indonesian))
	}
	if _, ok := Decode(`{"c":"no such catalog","k":"Close"}`); ok {
		t.Error("a phrase from an unknown catalog decoded")
	}
}

// Load refuses files that do not agree with the source language.
func TestLoadChecksEveryFile(t *testing.T) {
	for name, contents := range map[string]map[string]string{
		"an unknown message":         {"en": `{"Close": "Close"}`, "id": `{"Open": "Buka"}`},
		"other placeholders":         {"en": `{"Hello": "Hello {name}"}`, "id": `{"Hello": "Halo {nama}"}`},
		"a number as text":           {"en": `{"Page": "Page {page:number}"}`, "id": `{"Page": "Halaman {page}"}`},
		"plural forms with no other": {"en": `{"Files": {"one": "{count:number} file"}}`},
		"an unknown category":        {"en": `{"Files": {"single": "a", "other": "b"}}`},
		"a plural with no number":    {"en": `{"Files": {"one": "a file", "other": "files"}}`},
		"an unclosed brace":          {"en": `{"Hello": "Hello {name"}`},
		"no source file":             {"id": `{"Close": "Tutup"}`},
	} {
		if _, err := Load("broken", files(contents), "messages", English); err == nil {
			t.Errorf("%s: loaded", name)
		}
	}
}

// The catalog lists its languages, keys and placeholders for the
// generator and for tests, and what a translation leaves out.
func TestCatalogDescribesItself(t *testing.T) {
	catalog := load(t)
	if got := catalog.Languages(); got[0] != English || len(got) != 5 {
		t.Errorf("languages: %v", got)
	}
	if got := strings.Join(catalog.Keys(), ","); got != "Braces,Close,FilesChosen,PageOf" {
		t.Errorf("keys: %s", got)
	}
	if got := catalog.Placeholders("PageOf"); len(got) != 2 || got[0] != (Placeholder{Name: "page", Number: true}) {
		t.Errorf("placeholders: %v", got)
	}
	if got := strings.Join(catalog.Missing(Indonesian), ","); got != "Braces" {
		t.Errorf("missing: %s", got)
	}
}

// Match picks the language a reader wants most among those spoken.
func TestMatch(t *testing.T) {
	spoken := []Language{English, Indonesian, PortugueseBrazil, ChineseTraditional}
	for header, want := range map[string]Language{
		"":                        English,
		"id-ID,id;q=0.9,en;q=0.8": Indonesian,
		"de-DE,de;q=0.9":          English,
		"pt":                      PortugueseBrazil,
		"fr;q=0.9, pt-PT;q=0.8":   PortugueseBrazil,
		"en;q=0.1, id;q=0.5":      Indonesian,
		"zh-hant":                 ChineseTraditional,
		"zh-TW":                   ChineseTraditional,
		"in":                      Indonesian,
		"id;q=0, en":              English,
	} {
		if got := Match(header, spoken); got != want {
			t.Errorf("%q: got %s, want %s", header, got, want)
		}
	}
}

// A template writes a message's forms in a language, for a browser to fill.
func TestTemplate(t *testing.T) {
	catalog := load(t)
	for _, test := range []struct {
		key      string
		language Language
		want     string
	}{
		{"FilesChosen", Indonesian, `{"selector":"count","forms":{"other":"{count} berkas dipilih"}}`},
		{"FilesChosen", English, `{"selector":"count","forms":{"one":"{count} file chosen","other":"{count} files chosen"}}`},
		{"Close", PortugueseBrazil, `{"forms":{"other":"Fechar"}}`},
		{"Braces", English, `{"forms":{"other":"{{literal}} {name}"}}`},
	} {
		if got := catalog.Template(test.key).In(test.language); got != test.want {
			t.Errorf("%s in %s: got %s, want %s", test.key, test.language, got, test.want)
		}
	}
	template := catalog.Template("FilesChosen")
	decoded, ok := DecodeTemplate(template.Encode())
	if !ok || decoded.In(Arabic) != template.In(Arabic) {
		t.Errorf("the template does not decode: %v", decoded)
	}
	if _, ok := DecodeTemplate(catalog.Phrase("Close").Encode()); !ok {
		t.Error("a phrase with no arguments does not decode as a template")
	}
	if _, ok := DecodeTemplate(catalog.Phrase("PageOf", Number("page", 1), Number("total", 2)).Encode()); ok {
		t.Error("a phrase with arguments decodes as a template")
	}
}
