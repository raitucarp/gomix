package alias

import (
	"sort"
	"strconv"
	"strings"
)

// priority orders packages when two want the same alias: lower wins.
func priority(path string) int {
	switch {
	case path == Module:
		return 0
	case strings.HasPrefix(path, Module+"/components"):
		return 1
	case path == Module+"/element":
		return 2
	case path == Module+"/styles":
		return 3
	case path == Module+"/value":
		return 4
	default:
		return optional
	}
}

// optional is the priority of packages outside the core API.
const optional = 5

// local is the priority of the target module's own packages: an app's
// shared vocabulary wins every name, and gets no prefix.
const local = -1

// rank is a package's priority, counting the target's own packages.
func rank(p *pkgInfo) int {
	if p.local {
		return local
	}
	return priority(p.ImportPath)
}

// prefix is what a package's names get when they lose a conflict.
func prefix(p *pkgInfo) string {
	switch p.ImportPath {
	case Module:
		return "Gomix"
	case Module + "/element":
		return "Html"
	case Module + "/styles":
		return "Css"
	case Module + "/value":
		return "Value"
	}
	return camel(p.Name)
}

// isComponentPackage reports whether a components/ package holds a single
// compound component (it exports Root or New). Its names are flattened:
// accordion.Root -> Accordion, accordion.Item -> AccordionItem.
func isComponentPackage(p *pkgInfo, syms []*symbol) bool {
	if !strings.HasPrefix(p.ImportPath, Module+"/components/") {
		return false
	}
	for _, s := range syms {
		if s.pkg == p && s.kind == kindFunc && (s.name == "Root" || s.name == "New") {
			return true
		}
	}
	return false
}

func resolveNames(syms []*symbol, userNames map[string]bool, res *Result) []*symbol {
	flatten := map[*pkgInfo]bool{}
	for _, s := range syms {
		if _, seen := flatten[s.pkg]; !seen {
			flatten[s.pkg] = isComponentPackage(s.pkg, syms)
		}
	}
	byPkg := map[*pkgInfo][]string{}
	for _, s := range syms {
		byPkg[s.pkg] = append(byPkg[s.pkg], s.name)
	}
	for p, names := range byPkg {
		if rank(p) == optional {
			p.prefix = optionalPrefix(p, names)
		}
	}

	for _, s := range syms {
		s.desired = s.name
		if s.pkg.prefix != "" {
			s.desired = joinPrefix(s.pkg.prefix, s.name)
		}
		if flatten[s.pkg] {
			base := camel(s.pkg.Name)
			if s.pkg.directive != "" {
				base = s.pkg.directive
			}
			if s.name == "Root" || s.name == "New" {
				s.desired = base
			} else if !strings.HasPrefix(s.name, base) {
				s.desired = base + s.name
			}
		}
	}

	groups := map[string][]*symbol{}
	for _, s := range syms {
		groups[s.desired] = append(groups[s.desired], s)
	}
	taken := map[string]bool{}
	for name := range userNames {
		taken[name] = true
	}

	desiredNames := make([]string, 0, len(groups))
	for name := range groups {
		desiredNames = append(desiredNames, name)
	}
	sort.Strings(desiredNames)

	// First pass: winners claim their desired names.
	var losers []*symbol
	for _, name := range desiredNames {
		g := groups[name]
		sort.SliceStable(g, func(i, j int) bool {
			pi, pj := rank(g[i].pkg), rank(g[j].pkg)
			if pi != pj {
				return pi < pj
			}
			return g[i].pkg.ImportPath < g[j].pkg.ImportPath
		})
		// The package's own declaration keeps the name; the gomix names
		// that wanted it are renamed like any other loser.
		if userNames[name] {
			for _, s := range g {
				res.UserNames = append(res.UserNames, qualified(s))
			}
			losers = append(losers, g...)
			continue
		}
		// Optional packages (addons, icons, presets) never own a name they
		// share only with each other: htmx.Addon and modern_normalize.Addon
		// both get prefixes rather than one of them becoming "Addon".
		if len(g) > 1 && rank(g[0].pkg) == optional {
			losers = append(losers, g...)
			continue
		}
		g[0].alias = name
		taken[name] = true
		losers = append(losers, g[1:]...)
	}

	// Second pass: every loser is renamed, never dropped.
	for _, s := range losers {
		s.alias = freeName(loserNames(s), taken)
		taken[s.alias] = true
		res.Renamed[qualified(s)] = s.alias
	}

	var out []*symbol
	for _, s := range syms {
		if s.alias != "" {
			out = append(out, s)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].pkg.ImportPath != out[j].pkg.ImportPath {
			return out[i].pkg.ImportPath < out[j].pkg.ImportPath
		}
		return out[i].alias < out[j].alias
	})
	return out
}

// loserNames lists the names a loser may take, best first: its package
// prefix, then a longer prefix made from the import path. A name that
// already starts with the prefix is not given it twice; the plain
// concatenation comes after, for names that are the prefix itself
// (theme.Theme -> ThemeTheme).
func loserNames(s *symbol) []string {
	path := pathPrefix(s.pkg.ImportPath)
	if s.pkg.prefix != "" {
		return []string{prefixed(path, s.name), path + s.name}
	}
	own := prefix(s.pkg)
	return []string{prefixed(own, s.desired), prefixed(path, s.desired), own + s.desired, path + s.desired}
}

// freeName returns the first candidate not taken, else the first one with
// the smallest number that makes it free.
func freeName(candidates []string, taken map[string]bool) string {
	for _, candidate := range candidates {
		if !taken[candidate] {
			return candidate
		}
	}
	for number := 2; ; number++ {
		if candidate := candidates[0] + strconv.Itoa(number); !taken[candidate] {
			return candidate
		}
	}
}

// optionalPrefix picks the prefix for an optional package: its directive,
// else the first word every exported name shares (icon sets: fa5.FaBrand…,
// lu.Lu…), else the package name.
func optionalPrefix(p *pkgInfo, names []string) string {
	if p.directive != "" {
		return p.directive
	}
	if len(names) >= 10 {
		common := ""
		for i, n := range names {
			word := leadingWord(n)
			if len(word) == len(n) {
				common = ""
				break
			}
			if i == 0 {
				common = word
			} else if word != common {
				common = ""
				break
			}
		}
		if len(common) >= 2 {
			return common
		}
	}
	return camel(p.Name)
}

func qualified(s *symbol) string { return s.pkg.ImportPath + "." + s.name }

func pathPrefix(path string) string {
	rel := strings.TrimPrefix(strings.TrimPrefix(path, Module), "/")
	if rel == "" {
		return "Gomix"
	}
	return camel(rel)
}
