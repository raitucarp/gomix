package gomix

import (
	"log"

	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/schema"
)

// PageStructuredData describes a page for search engines in the
// schema.org vocabulary, such as a schema.WebSite on the home page or a
// schema.BreadcrumbList on any page. Give it to PageAt.
func PageStructuredData(things ...schema.Thing) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return PageScope, func(params ...any) {
			if page, ok := pageOf(params); ok {
				page.structuredData = append(page.structuredData, things...)
			}
		}
	}
}

// structuredDataScript is the script that holds the page's structured
// data, or nil when it has none.
func (page *Page) structuredDataScript() element.IsHeadElement {
	if len(page.structuredData) == 0 {
		return nil
	}
	document, err := schema.Document(page.structuredData...)
	if err != nil {
		log.Printf("Failed to write the structured data of %s: %v\n", page.path, err)
		return nil
	}
	return element.Script().TypeOf(element.ScriptTypeStructuredData).Content(string(document))
}
