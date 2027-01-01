package gomix

import (
	"fmt"
	"github.com/raitucarp/gomix/i18n"
	"io/fs"
	"maps"
	"slices"
	"strings"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/theme"
)

type scriptKind string

const (
	scriptUrl scriptKind = "url"
	scriptRaw scriptKind = "raw"
)

type script struct {
	kind    scriptKind
	data    string
	isDefer bool
}

type webPage struct {
	title         string
	titleTemplate string
	layout        components.IsComponent
	pages         []*Page
	// flattenedPages caches the resolved page tree; see flattenPages.
	flattenedPages []*Page
	fragments      []*Fragment
	// assets are the file systems whose files the app serves; see Assets.
	assets      []fs.FS
	theme       *theme.Theme
	scripts     []script
	stylesheets []string
	// resetStylesheets are imported into the reset cascade layer.
	resetStylesheets []string
	css              string
	// headElements go in the head of every page, after its title.
	headElements []element.IsHeadElement
	// description describes the pages that do not describe themselves.
	description string
	// siteAddress is where the site is published; see SiteAddress.
	siteAddress string
	// socialImage is the preview picture of pages without their own.
	socialImage *socialImage
	// files are served and written by a static build beside the pages;
	// see GeneratedFile.
	files []generatedFile
	// sitemap is whether the app lists its pages at /sitemap.xml.
	sitemap bool
	// pageCards draw a preview picture for each page; see PageCards.
	pageCards *PageCardSettings
	// languages are the languages the site speaks; see SiteLanguages.
	languages []i18n.Language
	// addressLanguages are the languages of the pages that name theirs.
	addressLanguages addressLanguages
}

func WebAddons(addons ...AppParam) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return WebScope, func(params ...any) {
			for _, addon := range addons {
				scope, runFn := addon(app)
				if scope == WebScope {
					runFn()
				}
			}
		}
	}
}

func Stylesheets(url ...string) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return WebScope, func(params ...any) {
			// Declaration order is the cascade order: keep it, drop repeats.
			app.web.stylesheets = appendUnique(app.web.stylesheets, url...)
		}
	}
}

func newSripts(scripts ...script) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return WebScope, func(params ...any) {
			// Declaration order is the load order (e.g. Alpine plugins must
			// load before Alpine core): keep it, drop repeats.
			app.web.scripts = appendUnique(app.web.scripts, scripts...)
		}
	}
}

func ScriptsDefer(urls ...string) AppParam {
	newScript := []script{}
	for _, u := range urls {
		newScript = append(newScript, script{kind: scriptUrl, isDefer: true, data: u})
	}
	return newSripts(newScript...)
}

func Scripts(urls ...string) AppParam {
	newScript := []script{}
	for _, u := range urls {
		newScript = append(newScript, script{kind: scriptUrl, data: u})
	}
	return newSripts(newScript...)
}

func JavaScripts(contents ...string) AppParam {
	newScript := []script{}
	for _, u := range contents {
		newScript = append(newScript, script{kind: scriptRaw, data: u})
	}
	return newSripts(newScript...)
}

func DefaultTitle(title string) AppParam {
	return func(app *Application) (scope Scope, fn func(params ...any)) {
		return WebScope, func(params ...any) {
			app.web.title = title
		}
	}
}

func TitleTemplate(title string) AppParam {
	return func(app *Application) (scope Scope, fn func(params ...any)) {
		return WebScope, func(params ...any) {
			app.web.titleTemplate = title
		}
	}
}

func NotFoundPage(params ...AppParam) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return WebScope, func(p ...any) {
			notFoundPage := newPage("/404")
			notFoundPage.kind = pageNotFound

			notFoundPageIndex := slices.IndexFunc(app.web.pages, func(p *Page) bool {
				return p.kind == pageNotFound
			})

			for _, param := range params {
				scope, fn := param(app)
				if scope == PageScope {
					fn(notFoundPage)
				}
			}

			app.web.pages[notFoundPageIndex] = notFoundPage
		}
	}
}

func PageAt(path LocationPath, params ...AppParam) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {

		return WebScope, func(p ...any) {
			if len(p) <= 0 {
				newPage := newPage(path)
				app.web.pages = append(app.web.pages, newPage)

				for _, param := range params {
					scope, fn := param(app)
					if scope == PageScope {
						fn(newPage)
					}

					if scope == WebScope {
						fn(newPage)
					}
				}
				return
			}

			if len(p) > 0 {
				if page, ok := p[0].(*Page); ok {
					newPage := newPage(path)
					page.children = append(page.children, newPage)

					for _, param := range params {

						scope, fn := param(app)
						if scope == PageScope {
							fn(newPage)
						}

						if scope == WebScope {
							fn(newPage)
						}

					}

					return
				}
			}

		}
	}
}

// Theme styles every page with newTheme. Given to PageAt, it styles that
// page alone, as PageTheme does, and leaves the app's theme as it is.
func Theme(newTheme *theme.Theme) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return WebScope, func(params ...any) {
			if len(params) > 0 {
				if page, ok := params[0].(*Page); ok {
					page.theme = newTheme
					return
				}
			}
			app.web.theme = newTheme
		}
	}
}

func FragmentAt(path FragmentPath, params ...AppParam) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return WebScope, func(p ...any) {
			fragment := newFragment(path)
			app.web.fragments = append(app.web.fragments, fragment)
			for _, param := range params {
				scope, fn := param(app)
				if scope == FragmentScope {
					fn(fragment)
				}
			}
		}
	}
}

func Layout(component components.IsComponent) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return WebScope, func(params ...any) {
			app.web.layout = components.Component(
				element.Body(
					element.Element(component),
				),
			)
		}
	}
}

type CSS map[string][]styles.ApplyProp

func Style(props ...styles.ApplyProp) []styles.ApplyProp {
	return props
}

func StyleGlobal(css CSS) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return WebScope, func(params ...any) {
			combinedCss := []string{}
			variantClassMap := map[string][]string{}
			variantPropsMap := map[string]map[string]string{}

			// Iterate rules in a stable order so the generated CSS is deterministic.
			for _, rule := range slices.Sorted(maps.Keys(css)) {
				props := css[rule]
				style := styles.ApplyStyle(app.web.theme, props...)

				classes := strings.SplitSeq(rule, ",")

				for className := range classes {
					className = strings.Trim(className, " ")
					for variant, props := range style {
						variantStyleName := styles.VariantNameOfAttr(string(variant)).Name()

						if variantPropsMap[variantStyleName] == nil {
							variantPropsMap[variantStyleName] = make(map[string]string)
						}

						style := []string{}
						for _, key := range slices.Sorted(maps.Keys(props)) {
							style = append(style, fmt.Sprintf("%s:%s", key, props[key]))
						}

						if len(style) > 0 {
							variantPropsMap[variantStyleName][className] = strings.Join(style, ";")
							if !slices.Contains(variantClassMap[variantStyleName], className) {

								variantClassMap[variantStyleName] = append(
									variantClassMap[variantStyleName], className,
								)
							}
						}

					}
				}
			}

			combinedCss = styles.ExtractCSSFromStyle(variantClassMap, variantPropsMap)

			// Each StyleGlobal call adds to the global stylesheet; addons
			// (e.g. Alpine's [x-cloak] rule) rely on not being overwritten.
			app.web.css = strings.Join(append([]string{app.web.css}, combinedCss...), "\n")
		}
	}
}

// appendUnique appends items to list in order, skipping any already present.
func appendUnique[T comparable](list []T, items ...T) []T {
	for _, item := range items {
		if !slices.Contains(list, item) {
			list = append(list, item)
		}
	}
	return list
}
