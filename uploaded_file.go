package gomix

import (
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"sync"
)

// ReceivedUploads are the files a request uploaded, waiting in temporary
// files, and the form's other fields. The files not moved with MoveTo are
// removed once the request ends.
type ReceivedUploads struct {
	Values url.Values
	Files  []*UploadedFile
}

// File is the first file uploaded in the form field named field.
func (received *ReceivedUploads) File(field string) (*UploadedFile, bool) {
	for _, file := range received.Files {
		if file.Field == field {
			return file, true
		}
	}
	return nil, false
}

// FilesOf are the files uploaded in the form field named field.
func (received *ReceivedUploads) FilesOf(field string) []*UploadedFile {
	var files []*UploadedFile
	for _, file := range received.Files {
		if file.Field == field {
			files = append(files, file)
		}
	}
	return files
}

// removeAll removes the files not moved.
func (received *ReceivedUploads) removeAll() {
	for _, file := range received.Files {
		file.remove()
	}
}

// UploadedFile is one file a request uploaded: the form field it came in,
// the name the browser gave it, its media type as its first bytes show,
// and its size.
type UploadedFile struct {
	Field     string
	Name      string
	MediaType MediaType
	Size      int64

	mutex sync.Mutex
	path  string
	moved bool
}

// Open opens the file to read it.
func (file *UploadedFile) Open() (*os.File, error) {
	file.mutex.Lock()
	defer file.mutex.Unlock()
	return os.Open(file.path)
}

// MoveTo keeps the file at destination, where it outlives the request;
// name destination yourself rather than after the browser's name, which
// anyone may choose.
func (file *UploadedFile) MoveTo(destination string) error {
	file.mutex.Lock()
	defer file.mutex.Unlock()
	if file.moved {
		return fmt.Errorf("gomix: %s was moved already", file.Name)
	}
	if err := os.Rename(file.path, destination); err != nil {
		// A rename cannot cross from one disk to another: copy instead.
		if err := copyFile(file.path, destination); err != nil {
			return err
		}
		os.Remove(file.path)
	}
	file.path = destination
	file.moved = true
	return nil
}

// remove removes the temporary file, unless it was moved.
func (file *UploadedFile) remove() {
	file.mutex.Lock()
	defer file.mutex.Unlock()
	if !file.moved {
		os.Remove(file.path)
	}
}

// copyFile copies the file at source to destination.
func copyFile(source, destination string) error {
	from, err := os.Open(source)
	if err != nil {
		return err
	}
	defer from.Close()
	to, err := os.OpenFile(destination, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	if _, err := io.Copy(to, from); err != nil {
		to.Close()
		os.Remove(destination)
		return err
	}
	return errors.Join(to.Close())
}
