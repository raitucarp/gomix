package gomix

import "strings"

// robotsAddress is where the robots file is served.
const robotsAddress LocationPath = "/robots.txt"

// RobotsRule is a rule of the robots file: a path crawlers may or may not
// fetch.
type RobotsRule struct {
	allowed bool
	path    LocationPath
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
		rules[index] = RobotsRule{allowed, path}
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
	for _, rule := range rules {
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
