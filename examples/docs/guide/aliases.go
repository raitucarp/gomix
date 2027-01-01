package guide

import "strconv"

func init() {
	Register(DocumentationPage{
		Section: Guides,
		Order:   6,
		Slug:    "aliases-and-shortcuts",
		Title:   "Aliases and shortcuts in depth",
		Summary: "Every flag and naming rule of gomix alias and gomix shortcuts.",
		Content: aliasesAndShortcuts,
	})
}

func aliasesAndShortcuts() IsComponent {
	return Content(
		Headline("Aliases and shortcuts in depth"),
		Lead("gomix alias writes a file that names the parts of the gomix API your package uses; gomix shortcuts writes one method per value of a component's options. This guide covers both commands completely."),
		ExternalLink("The short version is in Start", "/start/aliases"),

		Subheading("Where the command goes"),
		Paragraph("Put a go:generate line in any file of the package that should use the aliases, usually its doc.go or main.go. The command runs in that package's folder and writes alias.go next to it, in the same package."),
		CodeListing(aliasesGenerateLineSnippet),
		Paragraph("go generate runs it, reports what it wrote and lists any name it left to your own code:"),
		CodeListing(aliasesRunSnippet),
		Paragraph("The file is ordinary Go: type aliases for types, and variables or constants for functions and values, so App, Div and Accordion are exactly gomix.App, element.Div and accordion.Root. Generic functions are written as small wrapper functions, because Go cannot alias them. Commit the file; it is part of your source."),
		Paragraph("The file holds only the names your package uses, so what you need is what you get. Write a gomix name the file does not have yet, run go generate, and it is added; stop using one, and it goes. The command reads your files without compiling them, so it finds the new name while the code still fails to build for want of it. Pass -all to alias every name of the scope instead, for instance to browse the whole API in your editor's completion."),
		CodeListing(aliasesExcerptSnippet),

		Subheading("Flags"),
		CodeListing(aliasesFlagsSnippet),
		Paragraph("Package patterns are comma-separated. A pattern without a dot in its first element is a gomix package, so theme means github.com/raitucarp/gomix/theme; give the full import path for packages of other modules, including your own. A pattern ending in /... in -exclude also leaves out every package below it."),
		Paragraph("-tidy is on by default: after writing, the command runs go mod tidy, so the packages the new file imports are in go.mod and go.sum. Turn it off in a workspace or a module whose requirements you manage by hand."),
		CodeListing(aliasesExamplesSnippet),

		Subheading("The default scope"),
		Paragraph("Without -scope, the command covers the core API, which is all most apps need. -include adds to that list; -scope replaces it."),
		CodeListing(aliasesDefaultScopeSnippet),
		Paragraph("Some packages are never aliased: a main package, the package being written to, packages with internal in their path unless the scope names them, and test helper packages."),

		Subheading("How component names are flattened"),
		Paragraph("A component package that exports Root or New holds one compound component. Its names are flattened under the package name: Root becomes the package's own name, and every other name that does not already start with it gets it in front. Names already starting with the package name keep theirs."),
		DataTable([]string{"In the package", "In your package"},
			[]string{"accordion.Root", "Accordion"},
			[]string{"accordion.Item", "AccordionItem"},
			[]string{"accordion.Subtle", "AccordionSubtle"},
			[]string{"accordion.Variant (a type)", "AccordionVariant"},
			[]string{"accordion.RootComponent", "AccordionRootComponent"},
		),
		Paragraph("Packages of shared pieces, such as components/ui with its tokens and recipes, are not flattened: TokenInk, NewRecipe and PaletteBlue keep their names."),

		Subheading("Conflicts and prefixes"),
		Paragraph("When two packages want the same name, the one earlier in this order keeps it: the gomix package, then components, element, styles, and value. The others get their package's prefix; if that name is taken too, a longer prefix made from the import path."),
		DataTable([]string{"Package", "Prefix when it loses", "Example"},
			[]string{"github.com/raitucarp/gomix", "Gomix", "GomixPages, when your own Pages wins"},
			[]string{"element", "Html", "HtmlFragment, because gomix.Fragment is the htmx fragment"},
			[]string{"styles", "Css", "CssP, because element.P is the paragraph"},
			[]string{"value", "Value", "ValueSmall, because element.Small is the small element"},
			[]string{"anything else", "its name, in camel case", "ThemeTheme, because gomix.Theme is the app parameter"},
		),
		Paragraph("The command lists every renamed name when it runs. When a name you need comes out prefixed, use the prefixed name: P is the paragraph element, so the padding utility styles.P is CssP, though most code writes Px, Py or Pt instead."),

		Subheading("Optional packages"),
		Paragraph("Packages outside the core API (addons, icon sets, theme presets, the theme package) are optional, and all of their names carry a prefix, so they never claim a common word. The prefix is, in order: the package's //gomix:alias directive; else the first word every one of its names already shares, for packages with at least ten names, as icon sets do (LuInfo, LuHouse); else the package name. A name that already contains the prefix as a whole word is not prefixed twice: alpinejs.Alpine stays Alpine. Two optional packages never own a name they share, so htmx.Addon and the normalize addon's Addon both stay prefixed."),
		CodeListing(aliasesDirectiveSnippet),

		Subheading("Your own packages and your own names"),
		Paragraph("Packages of your own module, added with -include, are your app's vocabulary: they win every conflict and are never prefixed. This site's guide package includes the site package, so Headline and Content need no qualifier and the site's own Pages beats gomix's, which becomes GomixPages."),
		Paragraph("A name your package already declares is never aliased; your declaration wins, and the command says so. Rename yours, or use the gomix name qualified with its package in that one place."),

		Subheading("After upgrading gomix"),
		Paragraph("The alias file follows your code and the gomix version you build against. Run go generate after writing a new gomix name and after upgrading: anything removed from gomix fails to compile where you use it rather than at run time."),

		Subheading("gomix shortcuts"),
		Paragraph("gomix shortcuts is for component packages, gomix's own and yours. It reads the package and finds every option: an exported method that takes one value of a named type and returns its own receiver, so calls chain. For each exported constant of that type, in the package itself or in the package that declares the type, it writes a method with no arguments that calls the option with that constant: an option taking a ui.Palette gets PaletteBlue(), which passes ui.PaletteBlue. Constants of the standard library, such as time.Hour, are not options."),
		CodeListing(aliasesShortcutsExcerptSnippet),
		Bullets(
			"A constant whose name starts with the option's name keeps that name: SizeMd gives SizeMd(). Others get the option's name in front: Subtle gives VariantSubtle().",
			"Long names are shortcuts too, so a package that declares SizeMedium = SizeMd gets SizeMedium() beside SizeMd(). Another name for a value that already has a shortcut, and that does not start with the option's name, gets none.",
			"A method the type already declares is never replaced.",
			"Test files and the output file itself are not read.",
		),
		CodeListing(aliasesShortcutsFlagsSnippet),
		Paragraph("A component package runs only gomix shortcuts. Aliases are for the packages of an app: a library package that aliased gomix would export every alias as part of its own API, so gomix's components, like any library built on gomix, name what they use with its package, as in ui.PaletteBlue and element.Div."),
		CodeListing(aliasesShortcutsLineSnippet),
		Paragraph("A shortcut is the same call as the option, so the two render identical markup:"),
		Example("A shortcut and the option it calls", shortcutMatchesOption),

		Subheading("Generating many packages at once"),
		Paragraph("go generate ./... runs one package at a time, and for each gomix line it starts go run and then the tool. In an app with many packages, gomix generate does the same work faster: it runs several packages at once, and runs gomix alias and gomix shortcuts itself instead of starting them. The files it writes are the same."),
		CodeListing(aliasesGenerateManySnippet),
		Paragraph("A package waits for the packages of the list that it imports, so a generator reading another package's generated code finds it current. When a package fails, the packages that import it are skipped, the rest still run, and the command lists what failed. Packages with other go:generate lines, such as a generator of your own, are handed to go generate."),
		CodeListing(aliasesGenerateManyFlagsSnippet),
		Paragraph("gomix generate runs the gomix lines with its own code, so run it with go run from the same module as the packages, as the lines themselves do, and both use the gomix version in your go.mod."),
	)
}

func shortcutMatchesOption() IsComponent {
	questions := func() *AccordionRootComponent {
		return Accordion(
			AccordionItem("delivery", AccordionTrigger(Text("When will it arrive?")), AccordionContent(Text("Within two working days."))),
			AccordionItem("returns", AccordionTrigger(Text("Can I return it?")), AccordionContent(Text("Yes, within 30 days."))),
		)
	}
	shortcut := questions().VariantSubtle().Element()
	option := questions().Variant(AccordionSubtle).Element()
	identical := shortcut.Render() == option.Render()
	return Div(
		shortcut,
		Small(Text("VariantSubtle() and Variant(AccordionSubtle) render the same markup: "+strconv.FormatBool(identical))),
	).Element().Style(CssFlex(), FlexCol(), Gap(3))
}
