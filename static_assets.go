package gomix

import (
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

// copyAssets writes every file of the app's assets into directory, at its
// path there. A file of an earlier Assets wins over one at the same path in
// a later one, as it does when the app serves them.
func (app *Application) copyAssets(directory string) error {
	copied := map[string]bool{}
	return app.eachAsset(func(files fs.FS, name string) error {
		if copied[name] {
			return nil
		}
		copied[name] = true
		return copyAsset(files, name, filepath.Join(directory, filepath.FromSlash(name)))
	})
}

// copyAsset writes the file name of files to destination.
func copyAsset(files fs.FS, name string, destination string) error {
	source, err := files.Open(name)
	if err != nil {
		return err
	}
	defer source.Close()

	if err := os.MkdirAll(filepath.Dir(destination), 0755); err != nil {
		return err
	}
	target, err := os.Create(destination)
	if err != nil {
		return err
	}
	if _, err := io.Copy(target, source); err != nil {
		target.Close()
		return err
	}
	return target.Close()
}
