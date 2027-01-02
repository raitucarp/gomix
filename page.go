package gomix

import (
	"io"
	"net/http"
	"time"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/utility"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/i18n"
	"github.com/raitucarp/gomix/internal/generatedname"
	"github.com/raitucarp/gomix/schema"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/theme"
	"github.com/valyala/fasttemplate"
)

// type PageComponent func(page *Page) components.IsComponent
type PageSetup func(page *Page)
type PageParam func(page *Page)
type pageComponent func(page *Page) components.IsComponent
type PageParams []PageParam

type metadataField string

type pageKind string

const (
	pageNormal   pageKind = "normal"
	pageNotFound pageKind = "not_found"
	pageError    pageKind = "error"
)

type Page struct {
	path  LocationPath
	title string
	// titlePhrase names the page in each language in place of title; see
	// PageTitleTranslation.
	titlePhrase   *i18n.Phrase
	titleTemplate string
	component     pageComponent
	fragment      pageComponent
	layouts       []pageComponent
	layout        pageComponent
	children      []*Page
	metadata      map[metadataField]any
	kind          pageKind

	scripts     []script
	stylesheets []string
	// resetStylesheets are imported into the reset cascade layer.
	resetStylesheets []string
	css              string
	theme            *theme.Theme
	// headElements go in the head after the title: the app's, then the
	// page's own.
	headElements []element.IsHeadElement
	// description is the page's meta description; "" falls back to the
	// app's.
	description string
	// plainTitle is the page's title before the title template, for link
	// previews, which name the site apart.
	plainTitle string
	// siteAddress and siteName are the app's SiteAddress and Name.
	siteAddress string
	siteName    string
	socialImage *socialImage
	noIndex     bool
	modified    time.Time
	// structuredData describes the page for search engines.
	structuredData []schema.Thing
	// languages are the site's; language is the one this request's path
	// asks for.
	languages []i18n.Language
	language  i18n.Language
	// spoken are the languages PageLanguages names, and addressLanguages
	// the languages of every page that names them, for its links.
	spoken           []i18n.Language
	addressLanguages addressLanguages

	flattened bool
	request   *http.Request
	response  http.ResponseWriter
	params    map[string]any
	// redirect sends the reader on from this request's page; see
	// Page.Redirect.
	redirect *PageRedirect

	staticGenerationPaths []string
	// middleware wraps the page's requests; see PageMiddleware.
	middleware []Middleware
}

func newPage(path LocationPath) *Page {
	newPage := &Page{path: path,
		component: func(page *Page) components.IsComponent {
			return element.Element(element.Text(""))
		},
		request:  &http.Request{},
		metadata: map[metadataField]any{},
		kind:     pageNormal,
		params:   map[string]any{},
	}

	return newPage
}

func notFoundPageComponent(page *Page) components.IsComponent {
	return element.Div(element.Text("Not Found")).Element().Style(
		styles.Flex(), styles.WScreen(), styles.HScreen(),
		styles.JustifyCenter(), styles.ItemsCenter(),
	)
}

// handler serves the page. The registered *Page is a shared definition, so
// every request renders from its own copy that carries the request state.
func (page *Page) handler(w http.ResponseWriter, req *http.Request) {
	page.forRequest(w, req).write()
}

// forRequest returns a shallow copy of the page bound to a single request.
// Definition fields (layouts, scripts, theme, ...) are shared read-only;
// request, response and route params belong to the copy alone.
func (page *Page) forRequest(w http.ResponseWriter, req *http.Request) *Page {
	p := *page
	p.request = req
	p.response = w
	p.language = languageOf(req.URL.Path, page.languages)
	p.params = make(map[string]any, len(page.params))
	for key, value := range page.params {
		p.params[key] = value
	}
	if variables, err := pathVariables(string(page.path)); err == nil {
		for _, variable := range variables {
			p.params[variable.name] = req.PathValue(variable.name)
		}
	}
	return &p
}

func (page *Page) addLayouts(layout ...pageComponent) {
	page.layouts = append(page.layouts, layout...)
}

func (page *Page) addScripts(scripts ...script) {
	page.scripts = append(page.scripts, scripts...)
}

func (page *Page) addHeadElements(elements ...element.IsHeadElement) {
	page.headElements = append(page.headElements, elements...)
}

// inheritDescription takes description unless the page describes itself.
func (page *Page) inheritDescription(description string) {
	if page.description == "" {
		page.description = description
	}
}

func (page *Page) addStylesheets(urls ...string) {
	page.stylesheets = append(page.stylesheets, urls...)
}

func (page *Page) addResetStylesheets(urls ...string) {
	page.resetStylesheets = appendUnique(page.resetStylesheets, urls...)
}

func (page *Page) Theme(t *theme.Theme) {
	page.theme = t
}

func (page *Page) Inherit(path LocationPath, params ...PageParam) *Page {
	newPage := newPage(path)
	newPage.Theme(page.theme)

	return newPage
}

type Pages []*Page

func (page *Page) Request() *http.Request {
	return page.request
}

func (page *Page) Response() http.ResponseWriter {
	page.response.Header().Set("Content-Type", "text/html")
	return page.response
}

func (page *Page) write() {
	body := page.Render(element.LanguageCode(page.Language()))

	page.response.Header().Set("Content-Type", "text/html; charset=utf-8")
	if page.redirect != nil {
		page.redirect.send(page.response, page.request)
	} else if page.kind == pageNotFound {
		page.response.WriteHeader(http.StatusNotFound)
	}
	io.WriteString(page.response, body)
}

func (page *Page) flattenPages() (pages []*Page) {

	for _, p := range page.children {
		p.flattened = true

		p.applyTitle(page.title, page.titlePhrase, page.titleTemplate)

		layouts := []pageComponent{}
		if page.layout != nil && page.component != nil {
			layouts = append(layouts, page.layouts[:len(page.layouts)-1]...)
		} else {
			layouts = append(layouts, page.layouts...)
		}

		if p.layout != nil {
			layouts = append(layouts, p.layout)
		}
		layouts = append(layouts, p.component)

		p.addLayouts(layouts...)
		p.headElements = append(append([]element.IsHeadElement{}, page.headElements...), p.headElements...)
		p.inheritDescription(page.description)
		p.addStylesheets(page.stylesheets...)
		p.addResetStylesheets(page.resetStylesheets...)
		p.addScripts(page.scripts...)
		p.css = page.css + p.css
		if p.theme == nil {
			p.theme = page.theme
		}
		if p.spoken == nil {
			p.spoken = page.spoken
		}
		p.middleware = inheritMiddleware(page.middleware, p.middleware)

		pages = append(pages, p)
		if len(p.children) > 0 {
			pages = append(pages, p.flattenPages()...)
		}
	}

	return
}

func (page *Page) Children(pages Pages) {
	if page.flattened {
		return
	}
	page.children = append(page.children, pages...)
}

func (page *Page) Render(lang element.LanguageCode) string {
	// The page numbers the names its components declare from here, in the
	// order they come in its stylesheets, scripts and markup.
	names := generatedname.StartPage(page.nameAddress())
	theLayout := components.Component(utility.Slot())
	for _, pageLayout := range page.layouts {
		appliedLayout := pageLayout(page)
		theLayout = components.ApplyLayout(theLayout, appliedLayout)
	}
	language := i18n.Language(lang)
	translate(theLayout.Element().GetNode(), language, page.languages, page.addressLanguages)
	title, plainTitle := page.titlesIn(language)

	head := []element.IsHeadElement{
		element.Meta().CharSetUTF8(),
		element.Meta().NameViewport().Content("width=device-width, initial-scale=1.0"),
		element.Title(
			fasttemplate.New(title, "{", "}").ExecuteString(page.params),
		),
	}
	if page.description != "" {
		head = append(head, element.Meta().NameDescription().Content(page.description))
	}
	head = append(head, page.searchHead(fasttemplate.New(plainTitle, "{", "}").ExecuteString(page.params))...)
	for _, entry := range page.headElements {
		// Pages share the app's head elements: each renders its own copy.
		head = append(head, headCopy{entry.Element().Clone()})
	}

	for _, stylesheet := range page.stylesheets {
		head = append(head, element.Link().Href(stylesheet).Rel("stylesheet"))
	}

	for _, address := range page.sharedStylesheets(theLayout, names) {
		head = append(head, element.Link().Href(address).Rel("stylesheet"))
	}
	for _, address := range page.ownStylesheets(theLayout, names) {
		head = append(head, element.Link().Href(address).Rel("stylesheet"))
	}
	// The drawings move to sprites while their svg elements still say
	// their width and height, which painting moves into classes.
	shareDrawings(theLayout.Element().GetNode())
	if paint := paintDrawings(theLayout.Element().GetNode()); paint != "" {
		head = append(head, element.Link().Href(shareNamed(stylesheetAsset, paint, names)).Rel("stylesheet"))
	}

	for _, s := range page.scripts {
		if s.kind == scriptUrl {
			if s.isDefer {
				head = append(head, element.Script().Src(s.data).Defer())
			} else {
				head = append(head, element.Script().Src(s.data))
			}
		}
	}

	// The scripts the app adds are files every page running them shares,
	// loaded where they were written, so they run as they did inline.
	for _, contents := range joinScripts(page.scripts) {
		head = append(head, element.Script().Src(shareNamed(scriptAsset, contents, names)))
	}

	document := element.Html(
		element.Head(head...),
		element.Body(
			theLayout,
		),
	).Lang(lang)
	if language.Direction() == i18n.RightToLeft {
		document.Element().DirRtl()
	}
	rewriteDocument(page.request, document.Element().GetNode())
	layout := components.Component(document)

	return "<!DOCTYPE html>" + names.Rewrite(minifyPage(components.Render(layout)))
}

func StaticGenerationPath(paths ...string) AppParam {
	return func(app *Application) (scope Scope, fn func(params ...any)) {
		return PageScope, func(params ...any) {
			if len(params) > 0 {
				if page, ok := params[0].(*Page); ok {
					page.staticGenerationPaths = append(page.staticGenerationPaths, paths...)
				}
			}

		}
	}
}

func Metadata(metaParams ...AppParam) AppParam {
	return func(app *Application) (scope Scope, fn func(params ...any)) {
		return PageScope, func(params ...any) {

		}
	}
}

func PageComponent(component pageComponent) AppParam {
	return func(app *Application) (scope Scope, fn func(params ...any)) {
		return PageScope, func(params ...any) {
			if len(params) > 0 {
				if page, ok := params[0].(*Page); ok {
					page.component = component
				}
			}

		}
	}
}

func PageLayout(layout pageComponent) AppParam {
	return func(app *Application) (scope Scope, fn func(params ...any)) {
		return PageScope, func(params ...any) {
			if len(params) > 0 {
				if page, ok := params[0].(*Page); ok {
					page.layout = layout
				}
			}

		}
	}
}

func PageFragmentComponent(component pageComponent) AppParam {
	return func(app *Application) (scope Scope, fn func(params ...any)) {
		return PageScope, func(params ...any) {
			if len(params) > 0 {
				if page, ok := params[0].(*Page); ok {
					page.fragment = component
				}
			}

		}
	}
}
