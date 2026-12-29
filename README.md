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
  keyframes. Presets bring complete token systems, starting with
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

```go
package main

import (
	"github.com/raitucarp/gomix"
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/layout"
	"github.com/raitucarp/gomix/components/typography"
	"github.com/raitucarp/gomix/styles"
)

func Home(page *gomix.Page) components.IsComponent {
	return layout.VStack(
		typography.Text("Hello from gomix"),
	).Component().
		WScreen().HScreen().
		JustifyCenter().ItemsCenter()
}

func main() {
	gomix.App(
		gomix.Name("hello"),
		gomix.Port(3000),
		gomix.Web(
			gomix.TitleTemplate("{title} | Hello"),
			gomix.StyleGlobal(gomix.CSS{
				"body": gomix.Style(styles.BgSlate(950), styles.TextWhite()),
			}),
			gomix.PageAt("/",
				gomix.PageTitle("Home"),
				gomix.PageComponent(Home),
			),
		),
	)
}
```

Run it with `go run .` and open http://localhost:3000.

To generate a static site instead, replace `gomix.Port(3000)` with
`gomix.Static("./dist")`. Pages with route parameters list the paths to
generate with `gomix.StaticGenerationPath(...)`.

## Theme presets

A preset is a complete design-token system packaged as a gomix theme. Use it
as the app theme, or layer its tokens onto another theme:

```go
import "github.com/raitucarp/gomix/theme/presets/openprops"

gomix.Theme(openprops.Theme())

// or keep the default theme and add Open Props tokens to it
gomix.Theme(theme.Extend(theme.Default, openprops.Params()...))
```

Every token is a typed constant that renders `var(--name)`, so a typo is a
compile error: `openprops.Gray5`, `openprops.Size3`, `openprops.Shadow2`,
`openprops.Ease3`. Media queries are provided expanded, e.g.
`openprops.MediaMdNAbove`.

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

## License

[MIT](LICENSE)
