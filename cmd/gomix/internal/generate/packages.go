// Package generate runs go generate in many packages at once, each after
// the packages it imports, for gomix generate.
package generate

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Package is a package with go:generate directives.
type Package struct {
	ImportPath string
	Dir        string
	GoFiles    []string // the files it builds from, without tests
	Deps       []string // every package it imports, directly or not
	Error      *struct{ Err string }
}

// List returns the packages that patterns match, from dir, that have
// go:generate directives.
func List(dir string, patterns []string) ([]*Package, error) {
	arguments := append([]string{"list", "-e", "-json=ImportPath,Dir,GoFiles,Deps,Error"}, patterns...)
	command := exec.Command("go", arguments...)
	command.Dir = dir
	var errorOutput bytes.Buffer
	command.Stderr = &errorOutput
	output, err := command.Output()
	if err != nil {
		return nil, fmt.Errorf("go %s: %v\n%s", strings.Join(arguments, " "), err, errorOutput.String())
	}

	var packages []*Package
	decoder := json.NewDecoder(bytes.NewReader(output))
	for {
		var listed Package
		if err := decoder.Decode(&listed); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			return nil, err
		}
		if listed.Dir == "" {
			if listed.Error != nil {
				return nil, fmt.Errorf("%s: %s", listed.ImportPath, listed.Error.Err)
			}
			continue
		}
		found, err := hasDirectives(listed.Dir)
		if err != nil {
			return nil, err
		}
		if found {
			packages = append(packages, &listed)
		}
	}
	return packages, nil
}

// hasDirectives reports whether any Go file in dir has a go:generate line.
// It reads every Go file, whatever its build constraints, so it may find
// directives go generate would not run, but never misses one it would.
func hasDirectives(dir string) (bool, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		return false, err
	}
	for _, file := range files {
		found, err := fileHasDirective(file)
		if err != nil || found {
			return found, err
		}
	}
	return false, nil
}

// directive starts a go:generate line.
var directive = []byte("//go:generate ")

func fileHasDirective(path string) (bool, error) {
	source, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}
	return bytes.HasPrefix(source, directive) || bytes.Contains(source, append([]byte("\n"), directive...)), nil
}
