// Command gen generates the Open Props preset from the upstream open-props
// package at a pinned version. Run it with `go generate` in the preset
// directory; it downloads the source CSS and writes zz_generated.go and
// LICENSE next to the preset.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"go/format"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode"
)

const version = "1.7.23"

const baseURL = "https://unpkg.com/open-props@" + version

// sources are the upstream token files, in output order. group becomes the
// comment heading for the file's tokens.
var sources = []struct{ file, group string }{
	{"props.media.css", "Media queries"},
	{"props.colors.css", "Colors"},
	{"props.sizes.css", "Sizes"},
	{"props.fonts.css", "Typography"},
	{"props.easing.css", "Easing"},
	{"props.animations.css", "Animations"},
	{"props.shadows.css", "Shadows"},
	{"props.borders.css", "Borders"},
	{"props.aspects.css", "Aspect ratios"},
	{"props.zindex.css", "Z-index layers"},
	{"props.gradients.css", "Gradients"},
	{"props.masks.edges.css", "Masks: edges"},
	{"props.masks.corner-cuts.css", "Masks: corner cuts"},
}

type variable struct{ name, value string }

type keyframe struct{ name, body string }

// conditional holds tokens that apply inside an at-rule such as
// "@media (prefers-color-scheme: dark)" or "@supports (...)".
type conditional struct {
	condition string
	variables []variable
	keyframes []keyframe
}

type group struct {
	name         string
	variables    []variable
	keyframes    []keyframe
	conditionals []conditional
}

type media struct{ name, query string }

func main() {
	out := flag.String("out", ".", "preset directory to write into")
	flag.Parse()

	client := &http.Client{Timeout: 30 * time.Second}

	var groups []group
	var medias []media
	for _, src := range sources {
		css, err := fetch(client, baseURL+"/src/"+src.file)
		if err != nil {
			log.Fatal(err)
		}
		// props.media.css comes first, so custom media used by later files
		// is already known when they are parsed.
		g, m, err := parse(src.group, css, medias)
		if err != nil {
			log.Fatalf("%s: %v", src.file, err)
		}
		groups = append(groups, g)
		medias = append(medias, m...)
	}

	license, err := fetch(client, baseURL+"/LICENSE")
	if err != nil {
		log.Fatal(err)
	}

	code, err := render(groups, medias)
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(*out, "zz_generated.go"), code, 0o644); err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(*out, "LICENSE"), []byte(license), 0o644); err != nil {
		log.Fatal(err)
	}
}

func fetch(client *http.Client, url string) (string, error) {
	resp, err := client.Get(url)
	if err != nil {
		return "", fmt.Errorf("fetch %s: %w", url, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("fetch %s: %s", url, resp.Status)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", fmt.Errorf("read %s: %w", url, err)
	}
	return string(b), nil
}

var (
	commentRe     = regexp.MustCompile(`(?s)/\*.*?\*/`)
	importRe      = regexp.MustCompile(`@import\s+[^;]+;`)
	customMediaRe = regexp.MustCompile(`@custom-media\s+(--[\w-]+)\s+([^;]+);`)
	spaceRe       = regexp.MustCompile(`\s+`)
)

// parse reads one upstream file. It accepts exactly the structures Open Props
// uses and fails on anything else, so an upstream change can't be dropped
// silently.
func parse(name, css string, known []media) (group, []media, error) {
	g := group{name: name}
	var medias []media

	css = commentRe.ReplaceAllString(css, "")
	css = importRe.ReplaceAllString(css, "")
	for _, m := range customMediaRe.FindAllStringSubmatch(css, -1) {
		medias = append(medias, media{name: m[1], query: collapse(m[2])})
	}
	// Custom media may be built from other custom media, e.g.
	// --sm-phone: (--sm-only) and (--portrait). Expand until none remain.
	for range 8 {
		changed := false
		for i := range medias {
			expanded := expandCustomMedia(medias[i].query, append(known, medias...))
			if expanded != medias[i].query {
				medias[i].query = expanded
				changed = true
			}
		}
		if !changed {
			break
		}
	}
	for _, m := range medias {
		if strings.Contains(m.query, "(--") {
			return g, nil, fmt.Errorf("unresolved custom media in %s: %q", m.name, m.query)
		}
	}
	css = customMediaRe.ReplaceAllString(css, "")

	blocks, err := splitBlocks(css)
	if err != nil {
		return g, nil, err
	}
	for _, b := range blocks {
		switch {
		case isRootSelector(b.prelude):
			g.variables = append(g.variables, declarations(b.body)...)
		case strings.HasPrefix(b.prelude, "@keyframes"):
			g.keyframes = append(g.keyframes, keyframe{
				name: strings.TrimSpace(strings.TrimPrefix(b.prelude, "@keyframes")),
				body: collapse(b.body),
			})
		case strings.HasPrefix(b.prelude, "@media") || strings.HasPrefix(b.prelude, "@supports"):
			c := conditional{condition: expandCustomMedia(collapse(b.prelude), append(known, medias...))}
			if strings.Contains(c.condition, "(--") {
				return g, nil, fmt.Errorf("unresolved custom media in %q", b.prelude)
			}
			inner, err := splitBlocks(b.body)
			if err != nil {
				return g, nil, err
			}
			for _, ib := range inner {
				switch {
				case isRootSelector(ib.prelude):
					c.variables = append(c.variables, declarations(ib.body)...)
				case strings.HasPrefix(ib.prelude, "@keyframes"):
					c.keyframes = append(c.keyframes, keyframe{
						name: strings.TrimSpace(strings.TrimPrefix(ib.prelude, "@keyframes")),
						body: collapse(ib.body),
					})
				default:
					return g, nil, fmt.Errorf("unsupported rule %q inside %q", ib.prelude, b.prelude)
				}
			}
			g.conditionals = append(g.conditionals, c)
		default:
			return g, nil, fmt.Errorf("unsupported rule %q", b.prelude)
		}
	}
	return g, medias, nil
}

// expandCustomMedia replaces Open Props custom media such as (--OSdark) with
// the query it stands for, since browsers don't support @custom-media.
func expandCustomMedia(prelude string, medias []media) string {
	for _, m := range medias {
		prelude = strings.ReplaceAll(prelude, "("+m.name+")", m.query)
	}
	return prelude
}

func isRootSelector(prelude string) bool {
	p := collapse(prelude)
	return p == ":where(html)" || p == ":root" || p == "html"
}

type block struct{ prelude, body string }

// splitBlocks splits CSS into top-level `prelude { body }` blocks, honouring
// nested braces and quoted strings.
func splitBlocks(css string) ([]block, error) {
	var blocks []block
	depth, start, open := 0, 0, 0
	var quote rune
	for i, r := range css {
		if quote != 0 {
			if r == quote {
				quote = 0
			}
			continue
		}
		switch r {
		case '"', '\'':
			quote = r
		case '{':
			if depth == 0 {
				open = i
			}
			depth++
		case '}':
			depth--
			if depth < 0 {
				return nil, fmt.Errorf("unbalanced braces")
			}
			if depth == 0 {
				blocks = append(blocks, block{
					prelude: strings.TrimSpace(css[start:open]),
					body:    css[open+1 : i],
				})
				start = i + 1
			}
		}
	}
	if depth != 0 {
		return nil, fmt.Errorf("unbalanced braces")
	}
	if rest := strings.TrimSpace(css[start:]); rest != "" {
		return nil, fmt.Errorf("unexpected trailing CSS %q", rest)
	}
	return blocks, nil
}

// declarations splits a block body into custom property declarations,
// ignoring semicolons inside parentheses and quotes.
func declarations(body string) []variable {
	var vars []variable
	depth, start := 0, 0
	var quote rune
	flush := func(end int) {
		decl := strings.TrimSpace(body[start:end])
		start = end + 1
		if decl == "" {
			return
		}
		name, value, ok := strings.Cut(decl, ":")
		if !ok || !strings.HasPrefix(strings.TrimSpace(name), "--") {
			log.Fatalf("unexpected declaration %q", decl)
		}
		vars = append(vars, variable{
			name:  strings.TrimPrefix(strings.TrimSpace(name), "--"),
			value: collapse(value),
		})
	}
	for i, r := range body {
		if quote != 0 {
			if r == quote {
				quote = 0
			}
			continue
		}
		switch r {
		case '"', '\'':
			quote = r
		case '(':
			depth++
		case ')':
			depth--
		case ';':
			if depth == 0 {
				flush(i)
			}
		}
	}
	flush(len(body))
	return vars
}

func collapse(s string) string {
	return strings.TrimSpace(spaceRe.ReplaceAllString(s, " "))
}

// identifier turns a CSS name like "size-px-3" or "--OSdark" into a Go
// identifier like "SizePx3" or "OSdark".
func identifier(name string) string {
	var b strings.Builder
	upper := true
	for _, r := range strings.TrimLeft(name, "-") {
		if r == '-' || r == '.' || r == '_' {
			upper = true
			continue
		}
		if upper {
			b.WriteRune(unicode.ToUpper(r))
			upper = false
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func render(groups []group, medias []media) ([]byte, error) {
	var b bytes.Buffer
	w := func(format string, args ...any) { fmt.Fprintf(&b, format, args...) }

	w("// Code generated by internal/gen from open-props %s. DO NOT EDIT.\n\n", version)
	w("package openprops\n\n")
	w("// Version is the open-props release this preset was generated from.\n")
	w("const Version = %q\n\n", version)

	seen := map[string]string{}
	declare := func(ident, owner string) error {
		if prev, ok := seen[ident]; ok {
			return fmt.Errorf("identifier %s used by both %s and %s", ident, prev, owner)
		}
		seen[ident] = owner
		return nil
	}

	w("// Media queries, from Open Props' custom media.\n")
	w("const (\n")
	for _, m := range medias {
		ident := "Media" + identifier(m.name)
		if err := declare(ident, m.name); err != nil {
			return nil, err
		}
		w("\t%s Media = %q\n", ident, m.query)
	}
	w(")\n\n")

	for _, g := range groups {
		if len(g.variables) == 0 {
			continue
		}
		w("// %s\n", g.name)
		w("const (\n")
		for _, v := range g.variables {
			ident := identifier(v.name)
			if err := declare(ident, "--"+v.name); err != nil {
				return nil, err
			}
			w("\t%s Token = %q\n", ident, "--"+v.name)
		}
		w(")\n\n")
	}

	w("var variables = []variable{\n")
	for _, g := range groups {
		for _, v := range g.variables {
			w("\t{%q, %q},\n", v.name, v.value)
		}
	}
	w("}\n\n")

	w("var keyframes = []keyframe{\n")
	for _, g := range groups {
		for _, k := range g.keyframes {
			w("\t{%q, %q},\n", k.name, k.body)
		}
	}
	w("}\n\n")

	w("var conditionals = []conditional{\n")
	for _, g := range groups {
		for _, c := range g.conditionals {
			w("\t{condition: %q,\n", c.condition)
			if len(c.variables) > 0 {
				w("\t\tvariables: []variable{\n")
				for _, v := range c.variables {
					w("\t\t\t{%q, %q},\n", v.name, v.value)
				}
				w("\t\t},\n")
			}
			if len(c.keyframes) > 0 {
				w("\t\tkeyframes: []keyframe{\n")
				for _, k := range c.keyframes {
					w("\t\t\t{%q, %q},\n", k.name, k.body)
				}
				w("\t\t},\n")
			}
			w("\t},\n")
		}
	}
	w("}\n")

	return format.Source(b.Bytes())
}
