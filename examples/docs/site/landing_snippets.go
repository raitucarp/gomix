package site

import (
	_ "embed"
	"strings"
)

// landingApp is the small app the home page shows beside what it renders.
//
//go:embed snippets/landing_app.go.txt
var landingApp string

// landingInstall is the command that adds gomix to a module.
//
//go:embed snippets/landing_install.txt
var landingInstallFile string

var landingInstall = strings.TrimSpace(landingInstallFile)
