package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// cldrSource reads files of the cldr-json folder, from the web or from
// disk, each once.
type cldrSource struct {
	root  string
	files map[string][]byte
}

// read decodes the JSON file at path, relative to the cldr-json folder,
// into value.
func (source *cldrSource) read(path string, value any) error {
	content, err := source.bytes(path)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(content, value); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}

// bytes is the content of the file at path.
func (source *cldrSource) bytes(path string) ([]byte, error) {
	if content, found := source.files[path]; found {
		return content, nil
	}
	content, err := source.fetch(path)
	if err != nil {
		return nil, err
	}
	if source.files == nil {
		source.files = map[string][]byte{}
	}
	source.files[path] = content
	return content, nil
}

// fetch reads the file at path from the web or from disk.
func (source *cldrSource) fetch(path string) ([]byte, error) {
	if !strings.HasPrefix(source.root, "https://") {
		return os.ReadFile(filepath.Join(source.root, filepath.FromSlash(path)))
	}
	response, err := http.Get(source.root + "/" + path)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s", path, response.Status)
	}
	return io.ReadAll(response.Body)
}
