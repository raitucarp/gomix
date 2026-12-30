package gomix

import (
	"strings"

	"github.com/tdewolff/minify/v2"
	"github.com/tdewolff/minify/v2/css"
)

// propertyRuleStart begins a rule that registers a custom property.
const propertyRuleStart = "@property"

// declarationListMinifier minifies a list of declarations, such as the body
// of a rule, without the rule around it.
var declarationListMinifier = newDeclarationListMinifier()

func newDeclarationListMinifier() *minify.M {
	minifier := minify.New()
	minifier.Add("text/css", &css.Minifier{})
	return minifier
}

// declarationListType asks the CSS minifier for a declaration list, the way
// it minifies a style attribute.
const declarationListType = "text/css;inline=1"

// minifyPropertyRules returns the stylesheet with the body of every
// @property rule minified. The page minifier copies the body of an at-rule
// it does not know, @property among them, as it is, so these rules are
// minified here, once, instead of with each page.
func minifyPropertyRules(stylesheet string) string {
	var result strings.Builder
	rest := stylesheet
	for {
		start := strings.Index(rest, propertyRuleStart)
		if start < 0 {
			break
		}
		bodyStart := strings.IndexByte(rest[start:], '{')
		if bodyStart < 0 {
			break
		}
		bodyStart += start
		bodyEnd := strings.IndexByte(rest[bodyStart:], '}')
		if bodyEnd < 0 {
			break
		}
		bodyEnd += bodyStart
		result.WriteString(rest[:bodyStart+1])
		result.WriteString(minifyDeclarationList(rest[bodyStart+1 : bodyEnd]))
		result.WriteByte('}')
		rest = rest[bodyEnd+1:]
	}
	result.WriteString(rest)
	return result.String()
}

// minifyDeclarationList returns the declarations minified, or as they are
// when they cannot be minified.
func minifyDeclarationList(declarations string) string {
	minified, err := declarationListMinifier.String(declarationListType, declarations)
	if err != nil {
		return declarations
	}
	return minified
}
