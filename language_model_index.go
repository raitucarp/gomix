package gomix

import "strings"

// languageModelIndexAddress is where the index is served, as the llms.txt
// proposal names it.
const languageModelIndexAddress LocationPath = "/llms.txt"

// LanguageModelIndexSettings describe the site to large language models
// that read it: its title, a summary of what it is, more details if they
// help, and its pages in sections.
type LanguageModelIndexSettings struct {
	Title    string
	Summary  string
	Details  string
	Sections []LanguageModelSection
}

// LanguageModelSection is a heading of the index with the pages under it.
// A section titled "Optional" holds pages a reader may skip when it needs
// a shorter context.
type LanguageModelSection struct {
	Title string
	Links []LanguageModelLink
}

// LanguageModelLink is a page of the index: its title, its address on the
// site and what it holds.
type LanguageModelLink struct {
	Title       string
	Address     LocationPath
	Description string
}

// LanguageModelIndex serves /llms.txt: a Markdown index of the site for
// large language models, in the format the llms.txt proposal describes.
// With SiteAddress its links are whole addresses.
func LanguageModelIndex(settings LanguageModelIndexSettings) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return WebScope, func(params ...any) {
			app.web.files = append(app.web.files, generatedFile{languageModelIndexAddress, mediaTypeText, func() ([]byte, error) {
				return []byte(app.languageModelIndex(settings)), nil
			}})
		}
	}
}

// languageModelIndex writes the index.
func (app *Application) languageModelIndex(settings LanguageModelIndexSettings) string {
	title := settings.Title
	if title == "" {
		title = app.name
	}
	var index strings.Builder
	index.WriteString("# " + title + "\n")
	if settings.Summary != "" {
		index.WriteString("\n> " + settings.Summary + "\n")
	}
	if settings.Details != "" {
		index.WriteString("\n" + strings.TrimSpace(settings.Details) + "\n")
	}
	for _, section := range settings.Sections {
		index.WriteString("\n## " + section.Title + "\n\n")
		for _, link := range section.Links {
			address := string(link.Address)
			if app.web.siteAddress != "" {
				address = absoluteAddress(app.web.siteAddress, publishedPath(address))
			}
			index.WriteString("- [" + link.Title + "](" + address + ")")
			if link.Description != "" {
				index.WriteString(": " + link.Description)
			}
			index.WriteString("\n")
		}
	}
	return index.String()
}
