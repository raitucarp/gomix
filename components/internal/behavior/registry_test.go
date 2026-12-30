package behavior

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"
)

func TestScriptBundlesEveryBehaviour(t *testing.T) {
	script, err := Script()
	if err != nil {
		t.Fatalf("Script: %v", err)
	}
	for _, name := range dataNames {
		if !strings.Contains(script, string(name)) {
			t.Errorf("bundle lacks %s", name)
		}
	}
	for _, name := range magicNames {
		if !strings.Contains(script, string(name)) {
			t.Errorf("bundle lacks %s", name)
		}
	}
}

// TestNamesMatchScripts checks that every typed name has its script, which
// defines and registers it, and that every script has a typed name.
func TestNamesMatchScripts(t *testing.T) {
	expected := map[string]string{}
	for _, name := range dataNames {
		expected["scripts/data/"+string(name)+".js"] = "data"
	}
	for _, name := range magicNames {
		expected["scripts/magic/"+string(name)+".js"] = "magic"
	}

	found := map[string]bool{}
	fs.WalkDir(scripts, "scripts", func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			found[path] = true
		}
		return err
	})
	for path, kind := range expected {
		if !found[path] {
			t.Errorf("missing script %s", path)
			continue
		}
		content, _ := fs.ReadFile(scripts, path)
		name := strings.TrimSuffix(path[strings.LastIndex(path, "/")+1:], ".js")
		if !regexp.MustCompile(`\bfunction ` + name + `\(`).Match(content) {
			t.Errorf("%s does not define function %s", path, name)
		}
		if !strings.Contains(string(content), `Alpine.`+kind+`("`+name+`", `+name+`)`) {
			t.Errorf("%s does not register %s with Alpine.%s", path, name, kind)
		}
		delete(found, path)
	}
	for path := range found {
		t.Errorf("script %s has no typed name", path)
	}
}

func TestBindingsExistInTheirScripts(t *testing.T) {
	for binding, path := range map[bindingName]string{
		groupBinding: "scripts/data/gomixRovingFocus.js",
		itemBinding:  "scripts/data/gomixCollection.js",
	} {
		content, _ := fs.ReadFile(scripts, path)
		if !regexp.MustCompile(`(?m)^\s+` + string(binding) + `: \{`).Match(content) {
			t.Errorf("%s does not define the %s binding", path, binding)
		}
	}
}

func TestBundleRejectsInvalidJavaScript(t *testing.T) {
	broken := fstest.MapFS{"scripts/data/broken.js": {Data: []byte("function broken() { return {")}}
	if _, err := bundle(broken); err == nil {
		t.Error("bundle must fail on a script that is not valid JavaScript")
	}
}

func TestScriptIncludesRegisteredComponentScripts(t *testing.T) {
	RegisterScripts("test-component", fstest.MapFS{
		"scripts/thing.js": {Data: []byte(`document.addEventListener("alpine:init", () => Alpine.data("gomixTestThing", () => ({})))`)},
	})
	defer delete(componentScripts, "test-component")

	out, err := Script()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "gomixTestThing") {
		t.Error("registered component script missing from the bundle")
	}
}
