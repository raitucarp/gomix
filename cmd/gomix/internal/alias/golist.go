package alias

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"sort"
	"strings"
)

type pkgInfo struct {
	ImportPath string
	Name       string
	Dir        string
	GoFiles    []string
	Error      *struct{ Err string }

	directive string // prefix from a //gomix:alias comment
	prefix    string // prefix for the names of an optional package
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

func listPackages(dir string, patterns []string) ([]*pkgInfo, error) {
	args := append([]string{"list", "-e", "-json=ImportPath,Name,Dir,GoFiles,Error"}, patterns...)
	out, err := goCmd(dir, args...)
	if err != nil {
		return nil, err
	}
	var pkgs []*pkgInfo
	dec := json.NewDecoder(bytes.NewReader(out))
	for {
		var p pkgInfo
		if err := dec.Decode(&p); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			return nil, err
		}
		if p.Error != nil && len(p.GoFiles) == 0 {
			if strings.Contains(p.ImportPath, "...") {
				continue // a pattern that matched nothing
			}
			return nil, fmt.Errorf("%s: %s (is gomix required in go.mod?)", p.ImportPath, p.Error.Err)
		}
		pkgs = append(pkgs, &p)
	}
	return pkgs, nil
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
