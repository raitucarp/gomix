package gomix

import (
	"bytes"
	"io"
	"io/fs"
	"net/http"
	"path"
	"strings"
)

// Assets serves every file in files at its path there: favicon.ico at
// /favicon.ico, images/logo.png at /images/logo.png. A static build (see
// Static) copies the files into its output directory. A page at the same
// path wins over a file, and an earlier Assets over a later one.
//
//	//go:embed public
//	var public embed.FS
//
//	Web(Assets(public), ...) // public/logo.png at /public/logo.png
func Assets(files fs.FS) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return WebScope, func(params ...any) {
			app.web.assets = append(app.web.assets, files)
		}
	}
}

// eachAsset calls visit with every file of the app's assets and its path,
// in the order Assets declared them.
func (app *Application) eachAsset(visit func(files fs.FS, name string) error) error {
	for _, files := range app.web.assets {
		err := fs.WalkDir(files, ".", func(name string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() {
				return err
			}
			return visit(files, name)
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// routeAssets routes the path of every asset to the file with route. Pages
// are routed before it, so they win over a file at the same path. A file
// whose name has a brace, which a path takes for a variable, is left out.
func (app *Application) routeAssets(route func(method Method, path string, handler http.Handler) bool) {
	app.eachAsset(func(files fs.FS, name string) error {
		if !strings.ContainsAny(name, "{}") {
			route(MethodGet, "/"+name, assetHandler(files, name))
		}
		return nil
	})
}

// assetHandler serves the file name of files, with the content type of its
// extension and support for conditional and range requests. A client that
// accepts a compressed variant files holds beside it, such as name.br, as
// a static build under Compression writes, gets that variant.
func assetHandler(files fs.FS, name string) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		file := precompressedAsset(w, files, name, req)
		if file == nil {
			var err error
			if file, err = files.Open(name); err != nil {
				http.NotFound(w, req)
				return
			}
		}
		defer file.Close()

		info, err := file.Stat()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		content, seekable := file.(io.ReadSeeker)
		if !seekable {
			data, err := io.ReadAll(file)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			content = bytes.NewReader(data)
		}
		http.ServeContent(w, req, path.Base(name), info.ModTime(), content)
	}
}
