<img src="examples/docs/site/public/favicon.svg" alt="" width="96">

# gomix

gomix is a Go framework for building applications entirely in Go. Its first
target is the web: pages, layouts, styles and interactivity are written as typed
Go code and rendered to HTML on the server or generated as a static site, with
no template language and no JavaScript build step.

> gomix is in early development. APIs change between versions.

Documentation: https://gomix.raitucarp.name

## Features

- **Typed HTML.** Every HTML element is a Go builder (`element` package).
- **Utility styles.** Tailwind-style style functions (`styles`) compile to
  scoped CSS that contains only the rules a page uses.
- **Design tokens.** Themes (`theme`) emit CSS custom properties for colors,
  spacing, typography, breakpoints and more, with dark-mode overrides and
  keyframes. The default colours are the
  [Radix Colors](https://www.radix-ui.com/colors) scales. Presets bring complete token systems, starting with
  [Open Props](https://open-props.style) (`theme/presets/openprops`).
- **Components.** Layout, typography, disclosure, forms, overlays and more
  (`components/...`), built from elements and styles.
- **Interactivity without a bundler.** Addons wrap Alpine.js, htmx and
  hyperscript (`addons/...`).
- **Server or static.** Serve pages over HTTP, or generate a static site.
- **Icons.** 30+ icon sets, each in its own module (`icons/...`).

## Quick start

```sh
go get github.com/raitucarp/gomix
```

gomix code is written without package qualifiers: every element, style,
component and option is available by its own name. `main.go`:

```go
package main

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias

func Home(page *Page) IsComponent {
	return VStack(
		Text("Hello from gomix"),
	).Component().
		WScreen().HScreen().
		JustifyCenter().ItemsCenter()
}

func main() {
	App(
		Name("hello"),
		Port(3000),
		Web(
			TitleTemplate("{title} | Hello"),
			StyleGlobal(CSS{
				"body": Style(BgSlate(950), TextWhite()),
			}),
			PageAt("/",
				PageTitle("Home"),
				PageComponent(Home),
			),
		),
	)
}
```

```sh
go generate   # writes alias.go
go run .      # serves on http://localhost:3000
```

To generate a static site instead, replace `Port(3000)` with
`Static("./dist")`. Pages with route parameters list the paths to generate
with `StaticGenerationPath(...)`.

## Aliases

`gomix alias` writes `alias.go`, which names the parts of the gomix API your
package uses, so its code needs no package qualifiers. The file holds only
the names your package refers to: write a new one, run `go generate`, and it
is added. It reads the gomix version your module requires, so run
`go generate` again after upgrading gomix too.

```sh
go run github.com/raitucarp/gomix/cmd/gomix alias [flags]
```

- By default it covers the application (`gomix`), all components, HTML
  elements, styles and CSS values. Add optional packages with `-include`, for
  example `-include=addons/alpinejs,addons/htmx,icons/lucide`.
- Names are CamelCase. A component package with compound parts is flattened:
  `accordion.Root` becomes `Accordion`, `accordion.Item` becomes
  `AccordionItem`.
- When two packages export the same name, the first in the order
  application, components, elements, styles, values keeps it, and the others
  get a prefix: `Html` for elements (`HtmlText`, `HtmlButton`), `Css` for
  styles and `Value` for values.
- Names from addons, icon sets and presets carry the package's prefix, so
  they never take a generic name: `AlpineCore`, `HtmxAddon`,
  `OpenPropsGray5`, while icon sets keep their own (`FaBrandGithub`,
  `LuHouse`). A package sets its prefix with a `//gomix:alias Prefix` line.
- Names your package declares itself are left out, and the command lists
  them.
- `-all` aliases every name instead of only the ones you use. `-n` prints the
  file instead of writing it. `-o`, `-pkg` and `-exclude`
  change the file name, the package name and the packages covered.

## Theme presets

A preset is a complete design-token system packaged as a gomix theme. Add it
to your aliases with
`-include=theme,theme/presets/openprops`, then use it as the app theme, or
layer its tokens onto another theme:

```go
Theme(OpenPropsTheme())

// or keep the default theme and add Open Props tokens to it
Theme(ThemeExtend(ThemeDefault, OpenPropsParams()...))
```

Every token is a typed constant that renders `var(--name)`, so a typo is a
compile error: `OpenPropsGray5`, `OpenPropsSize3`, `OpenPropsShadow2`,
`OpenPropsEase3`. Media queries are provided expanded, e.g.
`OpenPropsMediaMdNAbove`.

Preset values are generated from the upstream package at a pinned version
(`go generate ./theme/presets/openprops`).

## Repository layout

| Path | Purpose |
| --- | --- |
| `/` (`gomix`) | Application, web pages, fragments, routing, static generation |
| `element/` | HTML element builders |
| `styles/` | Utility style functions and variants |
| `theme/`, `value/`, `constants/` | Design tokens and typed CSS values |
| `theme/presets/` | Ready-made token systems (Open Props) |
| `components/` | UI components |
| `addons/` | Alpine.js, htmx, hyperscript, Google Fonts, modern-normalize |
| `icons/` | Icon sets (one module per set) |
| `cmd/gomix/` | The `gomix` command (`gomix alias`) |
| `examples/` | The documentation site (`docs`) and a small demo (`simple`) |

## Development

The repository contains several Go modules. To work on them together against
the local sources, create a workspace (it is git-ignored):

```sh
go work init $(find . -name go.mod -not -path './.git/*' -exec dirname {} \; | sort)
go build github.com/raitucarp/gomix/...
go test github.com/raitucarp/gomix/...
```

Run the documentation site locally:

```sh
cd examples/docs
go run .         # serves on http://localhost:8080
go run . -ssg    # generates the static site into ./dist
```

## Credits

gomix builds on the work of others:

- The default colour scales are [Radix Colors](https://www.radix-ui.com/colors)
  by WorkOS (formerly Modulz), MIT License. See [theme/NOTICE](theme/NOTICE).
- The Open Props preset is generated from [Open Props](https://open-props.style)
  by Adam Argyle, MIT License. See
  [theme/presets/openprops/LICENSE](theme/presets/openprops/LICENSE).

## License

[MIT](LICENSE)
