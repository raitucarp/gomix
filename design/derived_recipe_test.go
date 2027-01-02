package design

import (
	"sync"
	"sync/atomic"
	"testing"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/theme"
)

// countedProperty sets property to value, and counts each time a recipe
// is compiled with it in compiled.
func countedProperty(compiled *atomic.Int64, property string, value string) styles.ApplyProp {
	written := styles.CSSProperty(property, value)
	return func(style *styles.Style) styles.StyleProp {
		compiled.Add(1)
		return written(style)
	}
}

// A design system's component looks are compiled once however many pages
// render them, at the same time too; a recipe registered in place of the
// component's shows on the next page, and another design system's look
// of the same component shows its own.
func TestComponentLooksCompileOnceForEveryPage(t *testing.T) {
	ui.NewRecipe("test-counted", ui.RecipeBase(ui.RootStyle(styles.CSSProperty("padding", "1rem"))))
	var compiled atomic.Int64
	definition := System("Counted",
		Component("test-counted", ui.RecipeVariant(ui.KeyVariant, "counted", ui.RootStyle(countedProperty(&compiled, "border-width", "2px")))),
	)
	markup := definition.Apply(element.Div()).Render()
	render := func() string { return components.PageStyles(theme.Default, page(t, markup)) }
	scope := `[data-design="counted"]`

	first := render()
	mustContain(t, first,
		scope+` .gomix-test-counted{padding:1rem}`,
		scope+` .gomix-test-counted[data-variant="counted"]{border-width:2px}`,
	)
	var pages sync.WaitGroup
	for range 8 {
		pages.Go(func() {
			if css := render(); css != first {
				t.Errorf("a later page got other styles:\n%s\nwant\n%s", css, first)
			}
		})
	}
	pages.Wait()
	if count := compiled.Load(); count != 1 {
		t.Errorf("the design system's look was compiled %d times for 9 pages, want once", count)
	}

	ui.NewRecipe("test-counted", ui.RecipeBase(ui.RootStyle(styles.CSSProperty("padding", "2rem"))))
	mustContain(t, render(),
		scope+` .gomix-test-counted{padding:2rem}`,
		scope+` .gomix-test-counted[data-variant="counted"]{border-width:2px}`,
	)
	render()
	if count := compiled.Load(); count != 2 {
		t.Errorf("the look was compiled %d times after its recipe was replaced once, want twice", count)
	}

	other := System("Counted Other",
		Component("test-counted", ui.RecipeVariant(ui.KeyVariant, "counted", ui.RootStyle(styles.CSSProperty("border-width", "4px")))),
	)
	mustContain(t, components.PageStyles(theme.Default, page(t, other.Apply(element.Div()).Render())),
		`[data-design="counted-other"] .gomix-test-counted[data-variant="counted"]{border-width:4px}`,
	)
}
