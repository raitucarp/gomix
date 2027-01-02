package gomix

import (
	"bytes"
	"compress/gzip"
	"io"
	"io/fs"
	"log"
	"mime"
	"os"
	"path/filepath"

	"github.com/andybalholm/brotli"
	"github.com/klauspost/compress/zstd"
)

// precompressStatic writes, beside every file of directory worth
// compressing, the file compressed with each of encodings at its best,
// which a static build can afford: index.html.br beside index.html. A
// variant that would not be smaller is not written.
func precompressStatic(directory string, settings compressionSettings) {
	written := 0
	err := filepath.WalkDir(directory, func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || isPrecompressed(name) {
			return err
		}
		if !compressible(mime.TypeByExtension(filepath.Ext(name))) {
			return nil
		}
		contents, err := os.ReadFile(name)
		if err != nil || len(contents) < settings.minimum {
			return err
		}
		for _, encoding := range settings.encodings {
			compressed, err := compressAtBest(encoding, contents)
			if err != nil {
				return err
			}
			if len(compressed) >= len(contents) {
				continue
			}
			if err := os.WriteFile(name+encoding.fileExtension(), compressed, 0644); err != nil {
				return err
			}
			written++
		}
		return nil
	})
	if err != nil {
		log.Printf("Failed to precompress %s: %v\n", directory, err)
		return
	}
	log.Printf("Generated: %d precompressed files in %s\n", written, directory)
}

// isPrecompressed is whether name is a compressed variant of another file.
func isPrecompressed(name string) bool {
	extension := filepath.Ext(name)
	for _, encoding := range defaultEncodings {
		if extension == encoding.fileExtension() {
			return true
		}
	}
	return false
}

// compressAtBest compresses contents with encoding at its smallest.
func compressAtBest(encoding ContentEncoding, contents []byte) ([]byte, error) {
	var compressed bytes.Buffer
	var writer io.WriteCloser
	switch encoding {
	case EncodingZstandard:
		encoder, err := zstd.NewWriter(&compressed, zstd.WithEncoderLevel(zstd.SpeedBestCompression))
		if err != nil {
			return nil, err
		}
		writer = encoder
	case EncodingBrotli:
		writer = brotli.NewWriterLevel(&compressed, brotli.BestCompression)
	default:
		encoder, err := gzip.NewWriterLevel(&compressed, gzip.BestCompression)
		if err != nil {
			return nil, err
		}
		writer = encoder
	}
	if _, err := writer.Write(contents); err != nil {
		return nil, err
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}
	return compressed.Bytes(), nil
}
