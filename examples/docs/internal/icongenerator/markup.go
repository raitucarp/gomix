package main

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// markupSize adds up how many bytes the SVG files below module make once
// a page renders them: parsed and serialised again the way gomix reads an
// icon, which can differ a lot from the size of the files themselves.
func markupSize(module string) (int, error) {
	total := 0
	err := filepath.WalkDir(module, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".svg") {
			return err
		}
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		size, err := renderedSize(content)
		total += size
		return err
	})
	return total, err
}

// renderedSize parses an SVG file as gomix does (element.SvgString) and
// returns the length of its serialised svg element.
func renderedSize(content []byte) (int, error) {
	nodes, err := html.ParseFragment(bytes.NewReader(content), &html.Node{Type: html.ElementNode, DataAtom: atom.Body, Data: "body"})
	if err != nil {
		return 0, err
	}
	var buffer bytes.Buffer
	for _, node := range nodes {
		if node.Data == "svg" {
			if err := html.Render(&buffer, node); err != nil {
				return 0, err
			}
		}
	}
	return buffer.Len(), nil
}
