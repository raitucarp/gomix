package hyperscript

import (
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"testing"

	"github.com/raitucarp/gomix/internal/generatedname"
)

// update rewrites the golden files from what the package writes now.
var update = flag.Bool("update", false, "rewrite the golden files")

// goldenCase is a case as the golden file keeps it.
type goldenCase struct {
	Name    string `json:"name"`
	Kind    string `json:"kind"`
	Written string `json:"written"`
}

// Every command, feature and expression writes the hyperscript the golden
// file holds. Each form in it was checked against hyperscript 0.9.94 in a
// browser: that it parses, and that it does what its Go name says.
func TestCasesWriteTheCheckedHyperscript(t *testing.T) {
	var got []goldenCase
	names := generatedname.StartDocument()
	for _, each := range cases() {
		got = append(got, goldenCase{Name: each.name, Kind: each.kind, Written: names.Rewrite(each.written)})
	}
	path := filepath.Join("testdata", "cases.json")
	if *update {
		encoded, err := json.MarshalIndent(got, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, append(encoded, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	stored, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var want []goldenCase
	if err := json.Unmarshal(stored, &want); err != nil {
		t.Fatal(err)
	}
	if len(got) != len(want) {
		t.Fatalf("%d cases written, %d in the golden file", len(got), len(want))
	}
	for index := range want {
		if got[index] != want[index] {
			t.Errorf("%s:\ngot  %s\nwant %s", want[index].Name, got[index].Written, want[index].Written)
		}
	}
}

// Templates, a component and definitions render the page the golden file
// holds, which was run in a browser with hyperscript and its component
// extension.
func TestPageRendersTheCheckedHtml(t *testing.T) {
	path := filepath.Join("testdata", "page.html")
	got := generatedname.StartDocument().Rewrite(page())
	if *update {
		if err := os.WriteFile(path, []byte(got+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	stored, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got+"\n" != string(stored) {
		t.Errorf("got\n%s\nwant\n%s", got, stored)
	}
}
