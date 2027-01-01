package formatbyte

import (
	"embed"
	formatnumber "github.com/raitucarp/gomix/components/format_number"
	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/element"
)

//go:embed scripts
var scripts embed.FS

func init() {
	behavior.RegisterScripts("format-byte", scripts)
}

// formatByteData is the browser behaviour that formats the size again.
const formatByteData behavior.ScriptData = "gomixFormatByte"

// refresh is whether, and in which locale, the browser formats the size
// again.
type refresh int

const (
	noRefresh refresh = iota
	refreshInLocale
	refreshInReaderLocale
)

// refreshOptions are what the browser formats the size with: the scaled
// value, and either an Intl unit or a label written after the number.
type refreshOptions struct {
	// Locale is empty to use the reader's language.
	Locale                formatnumber.Locale `json:"locale,omitempty"`
	Value                 float64             `json:"value"`
	MaximumFractionDigits int                 `json:"maximumFractionDigits"`
	Unit                  formatnumber.Unit   `json:"unit,omitempty"`
	UnitDisplay           UnitDisplay         `json:"unitDisplay"`
	Label                 string              `json:"label,omitempty"`
	Separator             string              `json:"separator,omitempty"`
}

// attach puts the refresh behaviour on the size's element, if chosen.
func (choice refresh) attach(element *element.HtmlElement, locale Locale, written writtenSize) {
	if choice == noRefresh {
		return
	}
	options := refreshOptionsOf(written)
	options.Locale = formatnumber.Locale(locale)
	if choice == refreshInReaderLocale {
		options.Locale = ""
	}
	formatByteData.Attach(element, options)
}

// refreshOptionsOf are what the browser formats a written size with, but
// for the locale.
func refreshOptionsOf(written writtenSize) refreshOptions {
	return refreshOptions{
		Value:                 written.value,
		MaximumFractionDigits: written.maximumFractionDigits,
		Unit:                  written.unit,
		UnitDisplay:           written.unitDisplay,
		Label:                 written.label,
		Separator:             written.separator,
	}
}

// Refresh formats the size again in the browser with Intl.NumberFormat,
// which knows every locale, once Alpine starts.
func (size *RootComponent) Refresh() *RootComponent {
	size.refresh = refreshInLocale
	return size
}

// ReaderLocale formats the size again in the browser in the reader's own
// language, once Alpine starts.
func (size *RootComponent) ReaderLocale() *RootComponent {
	size.refresh = refreshInReaderLocale
	return size
}
