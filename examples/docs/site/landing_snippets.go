package site

import (
	_ "embed"
	"strings"
)

// landingCard is the component the home page's hero shows beside what it
// renders.
//
//go:embed snippets/landing_card.go.txt
var landingCard string

// landingTypo is the same component with a method misspelt.
//
//go:embed snippets/landing_typo.go.txt
var landingTypo string

// landingTypoBuild is what the compiler says about landingTypo, word for
// word.
//
//go:embed snippets/landing_typo_build.txt
var landingTypoBuild string

// landingSchemes shows the component in both colour schemes at once.
//
//go:embed snippets/landing_schemes.go.txt
var landingSchemes string

// landingOrder is a few working controls, stacked.
//
//go:embed snippets/landing_order.go.txt
var landingOrder string

// landingInstall is the command that adds gomix to a module.
//
//go:embed snippets/landing_install.txt
var landingInstallFile string

var landingInstall = strings.TrimSpace(landingInstallFile)
