package shortcuts

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/importer"
	"go/token"
	"go/types"
	"io"
	"os"
	"os/exec"
	"slices"
	"strconv"
)

// exportImporter imports the packages that files depend on from the
// compiler's export data, which go list builds once and caches, instead of
// type-checking every dependency from source. It lists the imports rather
// than the package itself, so a package whose generated file is out of
// date still loads.
func exportImporter(fileSet *token.FileSet, directory string, files []*ast.File) (types.Importer, error) {
	exports, err := exportData(directory, importsOf(files))
	if err != nil {
		return nil, err
	}
	return importer.ForCompiler(fileSet, "gc", func(path string) (io.ReadCloser, error) {
		file := exports[path]
		if file == "" {
			return nil, fmt.Errorf("no export data for %s", path)
		}
		return os.Open(file)
	}), nil
}

// importsOf returns the sorted import paths of files.
func importsOf(files []*ast.File) []string {
	var paths []string
	for _, file := range files {
		for _, spec := range file.Imports {
			if path, err := strconv.Unquote(spec.Path.Value); err == nil && !slices.Contains(paths, path) {
				paths = append(paths, path)
			}
		}
	}
	slices.Sort(paths)
	return paths
}

// exportData maps each of paths and their dependencies to its export data
// file.
func exportData(directory string, paths []string) (map[string]string, error) {
	exports := map[string]string{}
	if len(paths) == 0 {
		return exports, nil
	}
	arguments := append([]string{"list", "-e", "-export", "-deps", "-json=ImportPath,Export,Error", "--"}, paths...)
	command := exec.Command("go", arguments...)
	command.Dir = directory
	var errorOutput bytes.Buffer
	command.Stderr = &errorOutput
	output, err := command.Output()
	if err != nil {
		return nil, fmt.Errorf("go list: %v\n%s", err, errorOutput.String())
	}
	decoder := json.NewDecoder(bytes.NewReader(output))
	for {
		var entry struct {
			ImportPath string
			Export     string
			Error      *struct{ Err string }
		}
		if err := decoder.Decode(&entry); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			return nil, err
		}
		if entry.Error != nil && slices.Contains(paths, entry.ImportPath) {
			return nil, fmt.Errorf("%s: %s", entry.ImportPath, entry.Error.Err)
		}
		exports[entry.ImportPath] = entry.Export
	}
	return exports, nil
}
