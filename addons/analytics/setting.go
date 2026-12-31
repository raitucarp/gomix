package analytics

// Setting is one of what Addon and OnThisPage are given: a provider, made
// with Plausible, Umami, GoogleAnalytics or Beacon, or a choice of how
// they all behave, such as RespectDoNotTrack.
type Setting interface {
	applyTo(chosen *configuration)
}

// configuration is everything the settings of a page chose.
type configuration struct {
	providers         []provider
	respectDoNotTrack bool
	dryRun            bool
}

// configure applies settings in order.
func configure(settings []Setting) configuration {
	var chosen configuration
	for _, setting := range settings {
		setting.applyTo(&chosen)
	}
	return chosen
}

// choice is a Setting that changes the configuration directly.
type choice func(chosen *configuration)

func (change choice) applyTo(chosen *configuration) { change(chosen) }

// RespectDoNotTrack keeps every provider from loading for visitors whose
// browser sends Do Not Track. Browsers no longer offer the signal and the
// standard behind it was abandoned, so it is off unless chosen; Global
// Privacy Control, its successor, is always respected.
func RespectDoNotTrack() Setting {
	return choice(func(chosen *configuration) { chosen.respectDoNotTrack = true })
}

// DryRun loads no provider and sends nothing: each page view and event is
// written to the page's Log instead, such as while developing a site.
// Consent is asked and kept as usual.
func DryRun() Setting {
	return choice(func(chosen *configuration) { chosen.dryRun = true })
}
