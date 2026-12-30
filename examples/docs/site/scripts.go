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

// playgroundScript lets a reader pick a component's variants.
//
//go:embed scripts/playground.js
var playgroundScript string

// templatePreviewScript sizes a template's frame.
//
//go:embed scripts/template_preview.js
var templatePreviewScript string

// notFoundScript guesses, on the missing page, which pages its address
// meant, and lets a reader type straight into its search box.
//
//go:embed scripts/not_found.js
var notFoundScript string

// lazyStylesheetsScript links a stylesheet once the element that names it
// comes near the viewport.
//
//go:embed scripts/lazy_stylesheets.js
var lazyStylesheetsScript string
