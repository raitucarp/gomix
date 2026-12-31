package gomix

import (
	"slices"
	"strings"
)

// robotsAddress is where the robots file is served.
const robotsAddress LocationPath = "/robots.txt"

// RobotsRule is a rule of the robots file: a path crawlers may or may not
// fetch.
type RobotsRule struct {
	allowed bool
	path    LocationPath
	// fragments stands for the paths of the app's fragments.
	fragments bool
}

// RobotsDisallowFragments asks crawlers not to fetch the app's fragments:
// parts of pages, with no head of their own, that scripts load into a
// page. Each is kept out by the shortest path that holds it and no page.
func RobotsDisallowFragments() []RobotsRule {
	return []RobotsRule{{fragments: true}}
}

// RobotsDisallow asks crawlers not to fetch what lies under each path,
// such as fragments only scripts load.
func RobotsDisallow(paths ...LocationPath) []RobotsRule {
	return robotsRules(false, paths)
}

// RobotsAllow lets crawlers fetch what lies under each path, inside one
// RobotsDisallow keeps them out of.
func RobotsAllow(paths ...LocationPath) []RobotsRule {
	return robotsRules(true, paths)
}

func robotsRules(allowed bool, paths []LocationPath) []RobotsRule {
	rules := make([]RobotsRule, len(paths))
	for index, path := range paths {
		rules[index] = RobotsRule{allowed: allowed, path: path}
	}
	return rules
}

// Robots writes /robots.txt for every crawler: the rules, in order, and
// where the sitemap is, when the app has one. With no rules, crawlers may
// fetch everything.
func Robots(rules ...[]RobotsRule) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return WebScope, func(params ...any) {
			var flat []RobotsRule
			for _, group := range rules {
				flat = append(flat, group...)
			}
			app.web.files = append(app.web.files, generatedFile{robotsAddress, mediaTypeText, func() ([]byte, error) {
				return []byte(app.robots(flat)), nil
			}})
		}
	}
}

// robots writes the robots file.
func (app *Application) robots(rules []RobotsRule) string {
	var lines []string
	lines = append(lines, "User-agent: *")
	if len(rules) == 0 {
		lines = append(lines, "Allow: /")
	}
	for _, rule := range app.expandRobotsRules(rules) {
		verb := "Disallow: "
		if rule.allowed {
			verb = "Allow: "
		}
		lines = append(lines, verb+string(rule.path))
	}
	if app.web.sitemap && app.web.siteAddress != "" {
		lines = append(lines, "", "Sitemap: "+absoluteAddress(app.web.siteAddress, string(sitemapAddress)))
	}
	return strings.Join(lines, "\n") + "\n"
}

// expandRobotsRules puts the paths of the app's fragments in place of a
// rule that stands for them.
func (app *Application) expandRobotsRules(rules []RobotsRule) []RobotsRule {
	var expanded []RobotsRule
	for _, rule := range rules {
		if !rule.fragments {
			expanded = append(expanded, rule)
			continue
		}
		expanded = append(expanded, robotsRules(false, app.fragmentPrefixes())...)
	}
	return expanded
}

// fragmentPrefixes are the shortest paths that each hold a fragment of
// the app and no page.
func (app *Application) fragmentPrefixes() []LocationPath {
	var pages []string
	for _, page := range app.flattenPages() {
		paths := page.staticGenerationPaths
		if len(paths) == 0 {
			paths = []string{string(page.path)}
		}
		for _, path := range paths {
			pages = append(pages, publishedPath(path))
		}
	}
	holdsPage := func(prefix string) bool {
		return slices.ContainsFunc(pages, func(page string) bool { return strings.HasPrefix(page, prefix) })
	}
	var prefixes []LocationPath
	for _, fragment := range app.web.fragments {
		paths := fragment.staticGenerationPaths
		if len(paths) == 0 {
			paths = []string{string(fragment.path)}
		}
		for _, path := range paths {
			prefix := shortestPrefixWithoutPages(publishedPath(path), holdsPage)
			if !slices.Contains(prefixes, prefix) {
				prefixes = append(prefixes, prefix)
			}
		}
	}
	slices.Sort(prefixes)
	return prefixes
}

// shortestPrefixWithoutPages is the shortest folder of path, path itself
// at the longest, for which holdsPage is false.
func shortestPrefixWithoutPages(path string, holdsPage func(prefix string) bool) LocationPath {
	for end := 1; end < len(path); end++ {
		if path[end] == '/' && !holdsPage(path[:end+1]) {
			return LocationPath(path[:end+1])
		}
	}
	return LocationPath(path)
}
