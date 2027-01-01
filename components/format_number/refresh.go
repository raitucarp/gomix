package formatnumber

import (
	"embed"
	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/element"
)

//go:embed scripts
var scripts embed.FS

func init() {
	behavior.RegisterScripts("format-number", scripts)
}

// formatNumberData is the browser behaviour that formats the number again.
const formatNumberData behavior.ScriptData = "gomixFormatNumber"

// refresh is whether, and in which locale, the browser formats the number
// again.
type refresh int

const (
	noRefresh refresh = iota
	refreshInLocale
	refreshInReaderLocale
)

// refreshOptions are what the browser formats the number with.
type refreshOptions struct {
	// Locale is empty to use the reader's language.
	Locale Locale  `json:"locale,omitempty"`
	Format options `json:"format"`
}

// attach puts the refresh behaviour on the number's element, if chosen.
func (choice refresh) attach(element *element.HtmlElement, locale Locale, chosen options) {
	switch choice {
	case refreshInLocale:
		formatNumberData.Attach(element, refreshOptions{Locale: locale, Format: chosen})
	case refreshInReaderLocale:
		formatNumberData.Attach(element, refreshOptions{Format: chosen})
	}
}

// Refresh formats the number again in the browser with Intl.NumberFormat,
// which knows every locale, once Alpine starts. The server's text is what
// shows before, and without, JavaScript.
func (number *RootComponent) Refresh() *RootComponent {
	number.refresh = refreshInLocale
	return number
}

// ReaderLocale formats the number again in the browser in the reader's
// own language, once Alpine starts.
func (number *RootComponent) ReaderLocale() *RootComponent {
	number.refresh = refreshInReaderLocale
	return number
}
