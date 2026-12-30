// Package math typesets mathematics with KaTeX.
//
// Write a formula in TeX, inline with Formula or on a line of its own with
// Equation, and install the addon. Only the pages that hold a formula load
// KaTeX; each formula is typeset in the browser, as HTML for the eye and
// MathML for screen readers. Before KaTeX runs, and without JavaScript,
// the TeX source shows as plain text.
//
//	Web(
//		MathAddon(),
//		PageAt("/", Page(P(
//			Text("Euler's identity, "),
//			MathFormula(`e^{i\pi} + 1 = 0`),
//			Text(", links five constants."),
//		))),
//	)
//
// Formulas that htmx swaps into a page are typeset when they arrive.
package math

//gomix:alias Math
