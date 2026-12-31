package messages

import (
	"bufio"
	"errors"
	"fmt"
	"go/parser"
	"go/token"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// PackageOf finds the name and import path of the Go package in
// directory, leaving out the file named output.
func PackageOf(directory, output string) (name, importPath string, err error) {
	fileSet := token.NewFileSet()
	entries, err := os.ReadDir(directory)
	if err != nil {
		return "", "", err
	}
	for _, entry := range entries {
		file := entry.Name()
		if entry.IsDir() || file == output || !strings.HasSuffix(file, ".go") || strings.HasSuffix(file, "_test.go") {
			continue
		}
		parsed, err := parser.ParseFile(fileSet, filepath.Join(directory, file), nil, parser.PackageClauseOnly)
		if err != nil {
			return "", "", err
		}
		name = parsed.Name.Name
		break
	}
	if name == "" {
		return "", "", errors.New("no Go file names the package; add a doc.go")
	}
	importPath, err = importPathOf(directory)
	return name, importPath, err
}

// importPathOf reads the module path from the nearest go.mod and adds the
// directory's place under it.
func importPathOf(directory string) (string, error) {
	absolute, err := filepath.Abs(directory)
	if err != nil {
		return "", err
	}
	for root := absolute; ; root = filepath.Dir(root) {
		module, err := modulePath(filepath.Join(root, "go.mod"))
		if err == nil {
			relative, err := filepath.Rel(root, absolute)
			if err != nil {
				return "", err
			}
			return path.Join(module, filepath.ToSlash(relative)), nil
		}
		if !errors.Is(err, os.ErrNotExist) {
			return "", err
		}
		if filepath.Dir(root) == root {
			return "", fmt.Errorf("%s is in no Go module", directory)
		}
	}
}

// modulePath reads the module line of a go.mod file.
func modulePath(file string) (string, error) {
	opened, err := os.Open(file)
	if err != nil {
		return "", err
	}
	defer opened.Close()
	lines := bufio.NewScanner(opened)
	for lines.Scan() {
		if module, found := strings.CutPrefix(strings.TrimSpace(lines.Text()), "module "); found {
			return strings.Trim(strings.TrimSpace(module), `"`), nil
		}
	}
	return "", fmt.Errorf("%s has no module line", file)
}
