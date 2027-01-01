package gomix

import (
	"github.com/raitucarp/gomix/i18n"
	"github.com/valyala/fasttemplate"
)

// PageTitle names one page, in its tab, in search results and in link
// previews. A {name} in it is the page's path variable of that name. Give
// it to PageAt.
//
//	PageAt("/greet/{name}", PageTitle("Hello {name}"))
func PageTitle(title string) AppParam {
	return func(app *Application) (scope Scope, fn func(params ...any)) {
		return PageScope, func(params ...any) {
			if page, ok := pageOf(params); ok {
				page.title = title
				page.titlePhrase = nil
			}
		}
	}
}

// PageTitleTranslation names one page with a phrase, which each page says
// in its own language, in its tab, in search results and in link
// previews, inside the title template as a plain title is. A preview
// picture PageCards draws names the page in the phrase's source language,
// because every language shares it. Give it to PageAt.
//
//	PageAt("/menu/", PageTitleTranslation(Messages.Menu()))
func PageTitleTranslation(phrase i18n.Phrase) AppParam {
	return func(app *Application) (scope Scope, fn func(params ...any)) {
		return PageScope, func(params ...any) {
			if page, ok := pageOf(params); ok {
				page.title = ""
				page.titlePhrase = &phrase
			}
		}
	}
}

// applyTitle names a page that names itself neither way with the default
// title or phrase, and fills the title template with its title. A page
// named with a phrase keeps the phrase, to say in each language, and is
// named in the source language until then.
func (page *Page) applyTitle(defaultTitle string, defaultPhrase *i18n.Phrase, titleTemplate string) {
	if page.title == "" && page.titlePhrase == nil {
		page.title = defaultTitle
		page.titlePhrase = defaultPhrase
	}
	if page.titlePhrase != nil {
		page.title = page.titlePhrase.String()
	}
	page.plainTitle = page.title
	page.titleTemplate = titleTemplate
	page.title = page.templatedTitle(page.plainTitle)
}

// templatedTitle is a title inside the page's title template, or the
// title alone when the app gives no template.
func (page *Page) templatedTitle(title string) string {
	if page.titleTemplate == "" {
		return title
	}
	return fasttemplate.New(page.titleTemplate, "{", "}").ExecuteString(map[string]any{
		"title": title,
	})
}

// titlesIn is the page's title in the language: whole, inside the title
// template, and plain, before it, for link previews, which name the site
// apart.
func (page *Page) titlesIn(language i18n.Language) (whole string, plain string) {
	if page.titlePhrase == nil {
		return page.title, page.plainTitle
	}
	plain = page.titlePhrase.In(language)
	return page.templatedTitle(plain), plain
}
