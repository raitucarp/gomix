package styles

import (
	"strconv"
	"strings"
	"testing"
)

// Pages that make a new argument for every render, such as a record's id,
// keep the concrete variants within their limit, while the variants a page
// still styles with keep their names and their CSS, and a forgotten one is
// named and styled as before when an element is styled with it again.
func TestParamVariantsStayWithinTheirLimit(t *testing.T) {
	inUse := Has(SelectorParam("> img"), color("red"))
	inUseCSS := renderCSS(t, ".c", inUse)
	inUseTemplate := withParams(has, []selectorParam{{value: "> img"}})
	inUseName := inUseTemplate.Name()
	dropped := withParams(data, []selectorParam{{value: `state="dropped"`}})
	droppedName := dropped.Name()
	droppedCSS := renderCSS(t, ".c", Data(SelectorParam(`state="dropped"`), color("blue")))

	padding := strings.Repeat("a", 1024)
	made := 3 * paramVariantLimit / len(padding)
	bound := 2*paramVariantLimit/len(padding) + 2
	for index := range made {
		withParams(data, []selectorParam{{value: `record="` + strconv.Itoa(index) + padding + `"`}})
		if index%1000 == 0 {
			// A page holding an element styled with the variant renders.
			if VariantNameOfAttr(inUseName) != inUseTemplate {
				t.Fatalf("the variant in use was forgotten after %d other arguments", index)
			}
		}
	}
	for cache, length := range map[string]int{"by name": paramVariantsByName.Length(), "by template": paramVariantsByTemplate.Length()} {
		if length > bound {
			t.Errorf("the variants %s hold %d after %d arguments, more than %d", cache, length, made, bound)
		}
	}

	if got := VariantNameOfAttr(inUseName); got != inUseTemplate {
		t.Errorf("the variant in use resolves to %q", got)
	}
	if css := renderCSS(t, ".c", inUse); css != inUseCSS {
		t.Errorf("the variant in use styles\n%s\nwant\n%s", css, inUseCSS)
	}
	if _, remembered := paramVariantByName(droppedName); remembered {
		t.Errorf("the variant no page used was kept after %d other arguments", made)
	}
	if again := withParams(data, []selectorParam{{value: `state="dropped"`}}); again != dropped || again.Name() != droppedName {
		t.Errorf("the forgotten variant came back as %q named %s, want %q named %s", again, again.Name(), dropped, droppedName)
	}
	if css := renderCSS(t, ".c", Data(SelectorParam(`state="dropped"`), color("blue"))); css != droppedCSS {
		t.Errorf("the forgotten variant styles\n%s\nwant\n%s", css, droppedCSS)
	}
}
