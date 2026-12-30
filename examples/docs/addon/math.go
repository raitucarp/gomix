package addon

func init() {
	Register(DocumentationPage{
		Section: Addons,
		Order:   6,
		Slug:    "math",
		Title:   "Math",
		Summary: "Typeset formulas and equations from TeX with KaTeX.",
		Icon:    AddonIcon("math"),
		Content: mathPage,
	})
}

func mathPage() IsComponent {
	return Content(
		Headline("Math"),
		Lead("Write mathematics in TeX and the math addon typesets it with KaTeX: inline in a sentence, or as an equation on a line of its own."),
		Subheading("Install"),
		CodeListing(mathInstallSnippet),
		Paragraph("Only pages that hold a formula load KaTeX, after their content. Each formula is typeset in the browser as HTML for the eye and MathML for screen readers. Without JavaScript the TeX source shows as text, so nothing is lost."),
		Note("Write TeX in a raw string, between backquotes, so its backslashes need no escaping."),

		Subheading("Inline formulas"),
		Paragraph("MathFormula sets a formula in the line of text around it."),
		Example("A formula in a sentence", mathInline),

		Subheading("Equations"),
		Paragraph("MathEquation sets a formula on a line of its own, centred and in display size. A long equation scrolls sideways instead of overflowing the page."),
		Example("Display equations", mathEquations),
		Example("Matrices and alignment", mathMatrix),

		Subheading("Accessible names"),
		Paragraph("KaTeX writes MathML that screen readers can read. When the words matter more than the symbols, Label gives the formula a name to read instead."),
		Example("A labelled formula", mathLabelled),

		Subheading("Every function"),
		DataTable(
			[]string{"Function", "What it does"},
			[]string{"MathAddon(version ...string)", "Typesets formulas with KaTeX: MathVersion, or the release given."},
			[]string{"MathFormula(tex string)", "A formula inside a line of text."},
			[]string{"MathEquation(tex string)", "A formula on a line of its own."},
			[]string{".Label(words string)", "The name screen readers read in place of the mathematics."},
			[]string{"MathVersion", "The KaTeX release the addon loads by default."},
		),
		ExternalLink("Functions KaTeX supports", "https://katex.org/docs/supported.html"),
	)
}
