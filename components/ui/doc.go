// Package ui is the vocabulary shared by gomix components.
//
// It holds the sizes, colour palettes, orientations and placements that
// component options take, the semantic tokens and palette tokens that
// component styles refer to, and recipes: the default styles of a
// component's parts, compiled once per page and selected by class name and
// data attributes rather than written onto every element.
//
// A page that renders recipe parts or a data-palette attribute gets, in its
// stylesheet, the tokens and the recipes it uses, inside cascade layers so
// that per-element utility styles always override them. Importing this
// package hooks that into page rendering (see components.PageStyles).
// Use installs the browser side: Alpine.js and the shared behaviours.
package ui
