package formatdate

import (
	"embed"
	"github.com/raitucarp/gomix/components/internal/behavior"
	"time"
)

//go:embed scripts
var scripts embed.FS

func init() {
	behavior.RegisterScripts("format-date", scripts)
}

// formatDateData is the browser behaviour that formats the date again.
const formatDateData behavior.ScriptData = "gomixFormatDate"

// refresh is whether, and in which locale, the browser formats the date
// again.
type refresh int

const (
	noRefresh refresh = iota
	refreshInLocale
	refreshInReaderLocale
)

// refreshOptions are what the browser formats the date with, named as the
// options of Intl.DateTimeFormat and Intl.RelativeTimeFormat.
type refreshOptions struct {
	// Locale is empty to use the reader's language.
	Locale    Locale    `json:"locale,omitempty"`
	DateStyle DateStyle `json:"dateStyle,omitempty"`
	TimeStyle TimeStyle `json:"timeStyle,omitempty"`
	// TimeZone is an IANA name, or empty for the reader's time zone.
	TimeZone string  `json:"timeZone,omitempty"`
	Relative bool    `json:"relative,omitempty"`
	Numeric  Numeric `json:"numeric,omitempty"`
	// Base is the instant relative times count from, or empty for now.
	Base string `json:"base,omitempty"`
}

// attach puts the refresh behaviour on the date's element, if chosen.
func (choice refresh) attach(date *RootComponent) {
	if choice == noRefresh {
		return
	}
	options := date.refreshOptions(choice)
	if choice == refreshInLocale {
		options.Locale = date.locale
	}
	formatDateData.Attach(date.element, options)
}

// refreshOptions are what the browser formats the date with, but for the
// locale: in the date's time zone, unless the reader's own is chosen.
func (date *RootComponent) refreshOptions(choice refresh) refreshOptions {
	options := refreshOptions{Relative: date.relative}
	if date.relative {
		options.Numeric = date.numeric
		if date.base != nil {
			options.Base = date.base.Format(time.RFC3339)
		}
	} else {
		if date.dateStyle != DateStyleNone {
			options.DateStyle = date.dateStyle
		}
		if date.timeStyle != TimeStyleNone {
			options.TimeStyle = date.timeStyle
		}
	}
	if choice != refreshInReaderLocale {
		options.TimeZone = date.localMoment().Location().String()
		if options.TimeZone == time.Local.String() {
			options.TimeZone = ""
		}
	}
	return options
}

// Refresh formats the date again in the browser with Intl, which knows
// every locale, once Alpine starts; a relative time then stays current,
// counted from the reader's clock.
func (date *RootComponent) Refresh() *RootComponent {
	date.refresh = refreshInLocale
	return date
}

// ReaderLocale formats the date again in the browser in the reader's own
// language and time zone, once Alpine starts.
func (date *RootComponent) ReaderLocale() *RootComponent {
	date.refresh = refreshInReaderLocale
	return date
}
