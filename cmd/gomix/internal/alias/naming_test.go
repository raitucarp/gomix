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
	if got["element.Home"] != "HtmlHome" {
		t.Errorf("element.Home -> %q, want HtmlHome: the package declares Home, so the gomix name is prefixed", got["element.Home"])
	}
	if len(res.UserNames) != 1 {
		t.Errorf("UserNames = %v, want element.Home only", res.UserNames)
	}
}

// TestEveryConflictIsRenamed checks that no exported name disappears: a
// name the package declares, or a loser whose prefixed names are taken too,
// still gets an alias.
func TestEveryConflictIsRenamed(t *testing.T) {
	pkg := func(path, name string) *pkgInfo { return &pkgInfo{ImportPath: path, Name: name} }
	element := pkg(Module+"/element", "element")
	styles := pkg(Module+"/styles", "styles")
	typography := pkg(Module+"/components/typography", "typography")
	icon := pkg(Module+"/components/icon", "icon")
	theme := pkg(Module+"/theme", "theme")
	root := pkg(Module, "gomix")
	sym := func(p *pkgInfo, name string, k kind) *symbol { return &symbol{pkg: p, name: name, kind: k} }
	syms := []*symbol{
		sym(element, "Caption", kindFunc),
		sym(styles, "Size", kindType),
		sym(icon, "Root", kindFunc),
		sym(icon, "IconSize", kindType),
		sym(typography, "Text", kindFunc),
		sym(element, "Text", kindFunc),
		sym(root, "Theme", kindFunc),
		sym(theme, "Theme", kindType),
	}
	// The package declares Caption, Size and Icon, and also both names
	// element.Text would get as a loser.
	user := map[string]bool{"Caption": true, "Size": true, "Icon": true, "HtmlText": true, "ElementText": true}
	res := &Result{Renamed: map[string]string{}}
	out := resolveNames(syms, user, res)

	got := map[string]string{}
	for _, s := range out {
		got[s.pkg.Name+"."+s.name] = s.alias
	}
	want := map[string]string{
		"element.Caption": "HtmlCaption",
		"styles.Size":     "CssSize",
		"icon.Root":       "ComponentsIcon",
		"icon.IconSize":   "IconSize",
		"typography.Text": "Text",
		"element.Text":    "HtmlText2",
		"gomix.Theme":     "Theme",
		"theme.Theme":     "ThemeTheme",
	}
	for k, w := range want {
		if got[k] != w {
			t.Errorf("%s -> %q, want %q", k, got[k], w)
		}
	}
	if len(out) != len(syms) {
		t.Errorf("%d of %d names aliased; skipped: %v", len(out), len(syms), res.Skipped)
	}
}

// TestIconPrefixIsNotDoubled checks icon names that start with the set's
// prefix and a digit: bs.Bs0Circle is Bs0Circle, not BsBs0Circle.
func TestIconPrefixIsNotDoubled(t *testing.T) {
	bootstrap := &pkgInfo{ImportPath: Module + "/icons/bootstrap-icons", Name: "bs"}
	remix := &pkgInfo{ImportPath: Module + "/icons/remix-icon", Name: "ri"}
	var syms []*symbol
	for _, name := range []string{"Bs0Circle", "Bs123", "BsAlarm", "BsAlarmFill", "BsApp", "BsArchive",
		"BsArrowUp", "BsBag", "BsBell", "BsBook", "BsBox"} {
		syms = append(syms, &symbol{pkg: bootstrap, name: name, kind: kindFunc})
	}
	for _, name := range []string{"Ri24HoursFill", "Ri4KLine", "RiAddFill", "RiAlarmFill", "RiAppsFill",
		"RiBankFill", "RiBellFill", "RiBookFill", "RiBoxFill", "RiCakeFill"} {
		syms = append(syms, &symbol{pkg: remix, name: name, kind: kindFunc})
	}
	res := &Result{Renamed: map[string]string{}}
	out := resolveNames(syms, nil, res)
	for _, s := range out {
		if s.alias != s.name {
			t.Errorf("%s -> %q, want %q", qualified(s), s.alias, s.name)
		}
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
	numbered := []string{"Bs0Circle", "Bs123", "BsAlarm", "BsApp", "BsBag", "BsBell", "BsBook", "BsBox", "BsCart", "BsDash"}
	if got := optionalPrefix(&pkgInfo{Name: "bootstrap"}, numbered); got != "Bs" {
		t.Errorf("icon set prefix with numbered names = %q, want Bs", got)
	}
	if got := optionalPrefix(&pkgInfo{Name: "alpinejs", directive: "Alpine"}, icons); got != "Alpine" {
		t.Errorf("directive prefix = %q, want Alpine", got)
	}
}
