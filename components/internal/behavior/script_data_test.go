package behavior

import (
	"testing"
	"testing/fstest"

	"github.com/raitucarp/gomix/element"
)

const (
	testData    ScriptData    = "gomixTestWidget"
	testBinding ScriptBinding = "handle"
)

var testScripts = fstest.MapFS{"scripts/gomixTestWidget.js": {Data: []byte(`function gomixTestWidget(options) {
  return {
    handle: {
      "@click"() {},
    },
  };
}
document.addEventListener("alpine:init", () => Alpine.data("gomixTestWidget", gomixTestWidget));
`)}}

func TestScriptDataAttachesAndBinds(t *testing.T) {
	root, part := element.Div().Element(), element.Button().Element()
	testData.Attach(root, map[string]int{"count": 2})
	testBinding.Bind(part)
	assertAttributes(t, root, map[string]string{"x-data": `gomixTestWidget({"count":2})`})
	assertAttributes(t, part, map[string]string{"x-bind": "handle"})
}

func TestCheckScript(t *testing.T) {
	if err := CheckScript(testScripts, testData, testBinding); err != nil {
		t.Errorf("valid script rejected: %v", err)
	}
	if CheckScript(testScripts, testData, "missing") == nil {
		t.Error("missing binding not reported")
	}
	if CheckScript(testScripts, "gomixOther") == nil {
		t.Error("missing script not reported")
	}
	broken := fstest.MapFS{"scripts/gomixTestWidget.js": {Data: []byte(`function gomixTestWidget() { return {
Alpine.data("gomixTestWidget", gomixTestWidget)`)}}
	if CheckScript(broken, testData) == nil {
		t.Error("invalid JavaScript not reported")
	}
}

func TestScriptDataAndBindingNameThemselves(t *testing.T) {
	if testData.Name() != "gomixTestWidget" || testBinding.Name() != "handle" {
		t.Errorf("names are %q and %q", testData.Name(), testBinding.Name())
	}
}
