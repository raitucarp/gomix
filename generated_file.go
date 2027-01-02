package gomix

import (
	"log"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"sync"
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

// writeFiles writes every generated file into the static site, as many at
// once as the machine runs goroutines in parallel, since drawing a card for
// every page takes a while. Files at the same address are written one
// after another in the order they were added, so the last one stays.
func (app *Application) writeFiles() {
	// Resolving the pages adds their preview pictures.
	app.flattenPages()
	var addresses []LocationPath
	byAddress := map[LocationPath][]generatedFile{}
	for _, file := range app.web.files {
		if _, seen := byAddress[file.address]; !seen {
			addresses = append(addresses, file.address)
		}
		byAddress[file.address] = append(byAddress[file.address], file)
	}
	pending := make(chan []generatedFile)
	var workers sync.WaitGroup
	for range min(runtime.GOMAXPROCS(0), max(len(addresses), 1)) {
		workers.Go(func() {
			for files := range pending {
				for _, file := range files {
					app.writeFile(file)
				}
			}
		})
	}
	for _, address := range addresses {
		pending <- byAddress[address]
	}
	close(pending)
	workers.Wait()
}

// writeFile writes a generated file into the static site, or logs why it
// cannot.
func (app *Application) writeFile(file generatedFile) {
	data, err := file.contents()
	if err != nil {
		log.Printf("Failed to make %s: %v\n", file.address, err)
		return
	}
	destination := filepath.Join(app.static, filepath.FromSlash(string(file.address)))
	if err := os.MkdirAll(filepath.Dir(destination), 0755); err != nil {
		log.Printf("Failed to create directory %s: %v\n", filepath.Dir(destination), err)
		return
	}
	if err := os.WriteFile(destination, data, 0644); err != nil {
		log.Printf("Failed to write file %s: %v\n", destination, err)
		return
	}
	log.Printf("Generated: %s\n", destination)
}
