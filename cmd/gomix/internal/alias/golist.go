package alias

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

type pkgInfo struct {
	ImportPath string
	Name       string
	Dir        string
	GoFiles    []string
	Error      *struct{ Err string }
	Module     *struct{ Path string }
	DepOnly    bool // listed only because a listed package imports it

	directive string // prefix from a //gomix:alias comment
	prefix    string // prefix for the names of an optional package
	local     bool   // part of the target's own module, which is not gomix
}

// targetModule returns the module of the package in dir.
func targetModule(dir string) (string, error) {
	out, err := goCmd(dir, "list", "-e", "-f", "{{if .Module}}{{.Module.Path}}{{end}}", ".")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

func goCmd(dir string, args ...string) ([]byte, error) {
	cmd := exec.Command("go", args...)
	cmd.Dir = dir
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("go %s: %v\n%s", strings.Join(args, " "), err, stderr.String())
	}
	return out, nil
}

// listing is what one go list run reports about the target and its scope.
type listing struct {
	packages []*pkgInfo        // the packages the patterns match
	names    map[string]string // import path -> package name, for every package and dependency
	// everything holds every package and dependency go list reported, by
	// import path.
	everything map[string]*pkgInfo
	module     string // the target's module, "" outside one
	target     bool   // whether the target package was listed
}

// listPackages lists the packages that patterns match, from the target in
// dir, in one go list run: the run also reports the target's module and,
// through -deps, the name of every package they import.
func listPackages(dir string, patterns []string) (*listing, error) {
	target, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	args := append([]string{"list", "-e", "-deps", "-json=ImportPath,Name,Dir,GoFiles,Error,Module,DepOnly", "."}, patterns...)
	out, err := goCmd(dir, args...)
	if err != nil {
		return nil, err
	}
	result := &listing{names: map[string]string{}, everything: map[string]*pkgInfo{}}
	decoder := json.NewDecoder(bytes.NewReader(out))
	for {
		var p pkgInfo
		if err := decoder.Decode(&p); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			return nil, err
		}
		if p.Name != "" {
			result.names[p.ImportPath] = p.Name
		}
		result.everything[p.ImportPath] = &p
		if p.DepOnly {
			continue
		}
		if sameDir(p.Dir, target) {
			result.target = true
			if p.Module != nil {
				result.module = p.Module.Path
			}
			if len(p.GoFiles) == 0 {
				continue // a target with no Go files yet
			}
		}
		if p.Error != nil && len(p.GoFiles) == 0 {
			if strings.Contains(p.ImportPath, "...") {
				continue // a pattern that matched nothing
			}
			return nil, fmt.Errorf("%s: %s (is gomix required in go.mod?)", p.ImportPath, p.Error.Err)
		}
		result.packages = append(result.packages, &p)
	}
	return result, nil
}

func packageNames(dir string, paths map[string]bool) (map[string]string, error) {
	names := map[string]string{}
	if len(paths) == 0 {
		return names, nil
	}
	list := make([]string, 0, len(paths))
	for p := range paths {
		list = append(list, p)
	}
	sort.Strings(list)
	out, err := goCmd(dir, append([]string{"list", "-e", "-f", "{{.ImportPath}} {{.Name}}"}, list...)...)
	if err != nil {
		return nil, err
	}
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if path, name, ok := strings.Cut(strings.TrimSpace(line), " "); ok && name != "" {
			names[path] = name
		}
	}
	return names, nil
}
