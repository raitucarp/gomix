package gomix

import (
	"net/http"
)

// compressionSettings are what Compression is told.
type compressionSettings struct {
	encodings []ContentEncoding
	minimum   int
}

// CompressionOption changes how Compression compresses.
type CompressionOption func(settings *compressionSettings)

// defaultCompressionMinimum is the fewest bytes worth compressing: below a
// kilobyte, the encoding's own bytes eat most of the gain.
const defaultCompressionMinimum = 1024

// Compression compresses what the app sends, when the client accepts it:
// with Zstandard, Brotli or gzip, the first of those its Accept-Encoding
// takes. It compresses text, such as pages, stylesheets, scripts, JSON
// and SVG, of a kilobyte or more, and leaves alone pictures and archives,
// which are compressed already, event streams and web sockets, and
// anything a handler compressed itself.
//
//	App(Compression(), Web(...))
//
// A static build under Compression writes each file worth compressing a
// second time beside itself, compressed with every encoding: index.html.br,
// index.html.gz and index.html.zst, which static hosts serve to the
// clients that accept them, as Assets does.
func Compression(options ...CompressionOption) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return AppScope, func(...any) {
			settings := compressionSettings{encodings: defaultEncodings, minimum: defaultCompressionMinimum}
			for _, option := range options {
				option(&settings)
			}
			app.compression = &settings
			app.addLayer(layerCompression, compressionLayer(settings))
		}
	}
}

// CompressionEncodings are the encodings to compress with, the one to use
// first when a client takes several first: EncodingZstandard,
// EncodingBrotli and EncodingGzip unless given.
func CompressionEncodings(encodings ...ContentEncoding) CompressionOption {
	return func(settings *compressionSettings) { settings.encodings = encodings }
}

// CompressionMinimum is the fewest bytes a body needs to be compressed: a
// kilobyte unless given.
func CompressionMinimum(bytes int) CompressionOption {
	return func(settings *compressionSettings) { settings.minimum = bytes }
}

// compressionLayer compresses each response the client accepts
// compressed.
func compressionLayer(settings compressionSettings) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
			encoding := negotiateEncoding(request.Header.Get(string(HeaderAcceptEncoding)), settings.encodings)
			if encoding == "" || request.Header.Get("Range") != "" {
				next.ServeHTTP(writer, request)
				return
			}
			response := &compressedResponse{ResponseWriter: writer, encoding: encoding, minimum: settings.minimum}
			defer response.finish()
			next.ServeHTTP(response, request)
		})
	}
}
