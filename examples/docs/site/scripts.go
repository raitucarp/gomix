package site

import _ "embed"

// colorSchemeScript applies and switches the reader's colour scheme.
//
//go:embed scripts/color_scheme.js
var colorSchemeScript string

// tableOfContentsScript marks the heading being read in "On this page".
//
//go:embed scripts/table_of_contents.js
var tableOfContentsScript string
