package generate

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Tool is the import path of the gomix command, as directives run it.
const Tool = "github.com/raitucarp/gomix/cmd/gomix"

// Directive is one go:generate line.
type Directive struct {
	File  string   // the file's name, in the package's folder
	Words []string // the command, split at spaces
}

// Directives returns every go:generate line of the package's Go files, in
// file-name order, whatever the files' build constraints.
func Directives(pkg *Package) ([]Directive, error) {
	files, err := filepath.Glob(filepath.Join(pkg.Dir, "*.go"))
	if err != nil {
		return nil, err
	}
	slices.Sort(files)
	var directives []Directive
	for _, file := range files {
		source, err := os.ReadFile(file)
		if err != nil {
			return nil, err
		}
		for line := range bytes.Lines(source) {
			if rest, found := bytes.CutPrefix(line, directive); found {
				directives = append(directives, Directive{
					File:  filepath.Base(file),
					Words: strings.Fields(string(rest)),
				})
			}
		}
	}
	return directives, nil
}

// Gomix returns the gomix command and arguments the directive runs, when it
// is exactly "go run github.com/raitucarp/gomix/cmd/gomix <command> ..."
// with plain words: no quotes and no $ expansions, which go generate would
// interpret.
func (d Directive) Gomix() (command string, arguments []string, found bool) {
	if len(d.Words) < 4 || d.Words[0] != "go" || d.Words[1] != "run" || d.Words[2] != Tool {
		return "", nil, false
	}
	for _, word := range d.Words {
		if strings.ContainsAny(word, "\"`'$\\") {
			return "", nil, false
		}
	}
	return d.Words[3], d.Words[4:], true
}

// GomixOnly returns the package's directives when go generate would run
// every one of them and each is a gomix command, so a caller holding the
// gomix commands can run them itself, in order. Otherwise it reports false,
// and the package is left to go generate.
func GomixOnly(pkg *Package, commands ...string) ([]Directive, bool, error) {
	directives, err := Directives(pkg)
	if err != nil || len(directives) == 0 {
		return nil, false, err
	}
	for _, d := range directives {
		command, _, found := d.Gomix()
		if !found || !slices.Contains(commands, command) || !slices.Contains(pkg.GoFiles, d.File) {
			return nil, false, nil
		}
	}
	return directives, true, nil
}
