package alias

import (
	"testing"
)

func TestResolveNames(t *testing.T) {
	pkg := func(path, name string) *pkgInfo { return &pkgInfo{ImportPath: path, Name: name} }
	root := pkg(Module, "gomix")
	el := pkg(Module+"/element", "element")
	st := pkg(Module+"/styles", "styles")
	typo := pkg(Module+"/components/typography", "typography")
	acc := pkg(Module+"/components/accordion", "accordion")
	htmx := pkg(Module+"/addons/htmx", "htmx")
	norm := pkg(Module+"/addons/modern-normalize", "modern_normalize")
	hs := pkg(Module+"/addons/hyperscript", "hyperscript")
	site := pkg("example.com/app/site", "site")
	site.local = true
	closeButton := pkg(Module+"/components/close_button", "close_button")
	iconButton := pkg(Module+"/components/iconbutton", "iconbutton")
	iconButton.directive = "IconButton"

	sym := func(p *pkgInfo, name string, k kind) *symbol { return &symbol{pkg: p, name: name, kind: k} }
	syms := []*symbol{
		sym(root, "Style", kindFunc),
		sym(el, "Style", kindFunc),
		sym(st, "Style", kindType),
		sym(el, "Text", kindFunc),
		sym(typo, "Text", kindFunc),
		sym(el, "Div", kindFunc),
		sym(acc, "Root", kindFunc),
		sym(acc, "Item", kindFunc),
		sym(acc, "AccordionProps", kindType),
		sym(htmx, "Addon", kindVar),
		sym(norm, "Addon", kindVar),
		sym(htmx, "Htmx", kindFunc),
		sym(hs, "Class", kindFunc),
		sym(st, "Class", kindFunc),
		sym(el, "Home", kindFunc),
		sym(acc, "Enclosed", kindConst),
		sym(site, "Title", kindFunc),
		sym(el, "Title", kindFunc),
		sym(closeButton, "New", kindFunc),
		sym(iconButton, "New", kindFunc),
		sym(iconButton, "Ghost", kindConst),
	}

	res := &Result{Renamed: map[string]string{}}
	out := resolveNames(syms, map[string]bool{"Home": true}, res)

	got := map[string]string{}
	for _, s := range out {
		got[s.pkg.Name+"."+s.name] = s.alias
	}
	want := map[string]string{
		"gomix.Style":              "Style",
		"element.Style":            "HtmlStyle",
		"styles.Style":             "CssStyle",
		"typography.Text":          "Text",
		"element.Text":             "HtmlText",
		"element.Div":              "Div",
		"accordion.Root":           "Accordion",
		"accordion.Item":           "AccordionItem",
		"accordion.AccordionProps": "AccordionProps",
		"htmx.Addon":               "HtmxAddon",
		"modern_normalize.Addon":   "ModernNormalizeAddon",
		"htmx.Htmx":                "Htmx",
		"styles.Class":             "Class",
		"hyperscript.Class":        "HyperscriptClass",
		"accordion.Enclosed":       "AccordionEnclosed",
		"site.Title":               "Title",
		"element.Title":            "HtmlTitle",
		"close_button.New":         "CloseButton",
		"iconbutton.New":           "IconButton",
		"iconbutton.Ghost":         "IconButtonGhost",
	}
	for k, w := range want {
		if got[k] != w {
			t.Errorf("%s -> %q, want %q", k, got[k], w)
		}
	}
	if _, ok := got["element.Home"]; ok {
		t.Errorf("element.Home was aliased although the package declares Home")
	}
	if len(res.UserNames) != 1 {
		t.Errorf("UserNames = %v, want element.Home only", res.UserNames)
	}
}

func TestOptionalPrefix(t *testing.T) {
	icons := []string{"FaBrandAndroid", "FaBrandApple", "FaSolidHome", "FaRegularStar",
		"FaBrandGithub", "FaSolidUser", "FaSolidCog", "FaRegularBell", "FaSolidX1", "FaBrandGo"}
	if got := optionalPrefix(&pkgInfo{Name: "fa5"}, icons); got != "Fa" {
		t.Errorf("icon set prefix = %q, want Fa", got)
	}
	if got := optionalPrefix(&pkgInfo{Name: "modern_normalize"}, []string{"Addon", "AddonName"}); got != "ModernNormalize" {
		t.Errorf("small package prefix = %q, want ModernNormalize", got)
	}
	if got := optionalPrefix(&pkgInfo{Name: "alpinejs", directive: "Alpine"}, icons); got != "Alpine" {
		t.Errorf("directive prefix = %q, want Alpine", got)
	}
}
