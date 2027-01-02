package gomix

import (
	"io/fs"
	"net/http"
)

// precompressedAsset is the variant of the asset name that files holds
// compressed, such as name.br, for an encoding the request accepts, with
// its Content-Encoding set on writer; nil when files holds none the
// request takes. A range request gets the file itself, whose bytes its
// ranges count.
func precompressedAsset(writer http.ResponseWriter, files fs.FS, name string, request *http.Request) fs.File {
	if request.Header.Get("Range") != "" {
		return nil
	}
	var held []ContentEncoding
	for _, encoding := range defaultEncodings {
		if info, err := fs.Stat(files, name+encoding.fileExtension()); err == nil && !info.IsDir() {
			held = append(held, encoding)
		}
	}
	if len(held) == 0 {
		return nil
	}
	addVary(writer.Header(), HeaderAcceptEncoding)
	encoding := negotiateEncoding(request.Header.Get(string(HeaderAcceptEncoding)), held)
	if encoding == "" {
		return nil
	}
	file, err := files.Open(name + encoding.fileExtension())
	if err != nil {
		return nil
	}
	writer.Header().Set(string(HeaderContentEncoding), string(encoding))
	return file
}
