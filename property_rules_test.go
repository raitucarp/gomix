package gomix

import "testing"

func TestMinifyPropertyRulesMinifiesTheirBodies(t *testing.T) {
	stylesheet := "a {\n  color: red;\n}\n@property --shadow {\n  syntax: \"*\";\n  inherits: false;\n  initial-value: 0 0 #0000;\n}\n@property --x {\n  inherits: false;\n}\n"
	want := "a {\n  color: red;\n}\n@property --shadow {syntax:\"*\";inherits:false;initial-value:0 0 #0000}\n@property --x {inherits:false}\n"

	if got := minifyPropertyRules(stylesheet); got != want {
		t.Errorf("minifyPropertyRules =\n%q\nwant\n%q", got, want)
	}
}

func TestMinifyPropertyRulesLeavesOtherStylesheetsAlone(t *testing.T) {
	stylesheet := "a {\n  color: red;\n}\n"

	if got := minifyPropertyRules(stylesheet); got != stylesheet {
		t.Errorf("minifyPropertyRules changed %q into %q", stylesheet, got)
	}
}
