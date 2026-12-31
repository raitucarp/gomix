package gomix

import (
	"log"
	"net/http"
	"os"
	"path/filepath"
)

// generatedFile is a file the app makes rather than reads from disk.
type generatedFile struct {
	address   LocationPath
	mediaType string
	contents  func() ([]byte, error)
}

// GeneratedFile serves what contents makes at address, as mediaType, and a
// static build writes it there, as for a picture drawn for each page. The
// sitemap, the robots file and feeds are generated files.
func GeneratedFile(address LocationPath, mediaType string, contents func() ([]byte, error)) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return WebScope, func(params ...any) {
			app.web.files = append(app.web.files, generatedFile{address, mediaType, contents})
		}
	}
}

// handler serves the file.
func (file generatedFile) handler(w http.ResponseWriter, r *http.Request) {
	data, err := file.contents()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", file.mediaType)
	w.Write(data)
}

// writeFiles writes every generated file into the static site.
func (app *Application) writeFiles() {
	// Resolving the pages adds their preview pictures.
	app.flattenPages()
	for _, file := range app.web.files {
		data, err := file.contents()
		if err != nil {
			log.Printf("Failed to make %s: %v\n", file.address, err)
			continue
		}
		destination := filepath.Join(app.static, filepath.FromSlash(string(file.address)))
		if err := os.MkdirAll(filepath.Dir(destination), 0755); err != nil {
			log.Printf("Failed to create directory %s: %v\n", filepath.Dir(destination), err)
			continue
		}
		if err := os.WriteFile(destination, data, 0644); err != nil {
			log.Printf("Failed to write file %s: %v\n", destination, err)
			continue
		}
		log.Printf("Generated: %s\n", destination)
	}
}
