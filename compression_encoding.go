package gomix

import (
	"compress/gzip"
	"io"
	"mime"
	"strconv"
	"strings"
	"sync"

	"github.com/andybalholm/brotli"
	"github.com/klauspost/compress/zstd"
)

// ContentEncoding is how a body is compressed on its way to the client,
// as Accept-Encoding and Content-Encoding name it.
type ContentEncoding string

// The encodings gomix compresses with.
const (
	// EncodingZstandard is Zstandard: as small as Brotli, and quicker.
	EncodingZstandard ContentEncoding = "zstd"
	// EncodingBrotli is Brotli, which every browser reads.
	EncodingBrotli ContentEncoding = "br"
	// EncodingGzip is gzip, which every client reads.
	EncodingGzip ContentEncoding = "gzip"
)

// defaultEncodings are the encodings Compression prefers, best first.
var defaultEncodings = []ContentEncoding{EncodingZstandard, EncodingBrotli, EncodingGzip}

// fileExtension is the extension a file compressed with the encoding has
// beside the file itself, as a static build writes it.
func (encoding ContentEncoding) fileExtension() string {
	switch encoding {
	case EncodingZstandard:
		return ".zst"
	case EncodingBrotli:
		return ".br"
	case EncodingGzip:
		return ".gz"
	}
	return ""
}

// compressor writes through an encoder to its destination, and can be
// pointed at another destination and used again.
type compressor interface {
	io.WriteCloser
	Flush() error
	Reset(destination io.Writer)
}

// compressors keep encoders for use again, one pool per encoding: making
// one takes far longer than compressing a page.
var compressors = map[ContentEncoding]*sync.Pool{
	EncodingZstandard: {New: func() any {
		encoder, _ := zstd.NewWriter(nil, zstd.WithEncoderLevel(zstd.SpeedDefault), zstd.WithEncoderConcurrency(1))
		return encoder
	}},
	EncodingBrotli: {New: func() any {
		return brotli.NewWriterLevel(nil, 5)
	}},
	EncodingGzip: {New: func() any {
		writer, _ := gzip.NewWriterLevel(nil, gzip.DefaultCompression)
		return writer
	}},
}

// borrowCompressor is an encoder for encoding writing to destination;
// give it back with returnCompressor once closed.
func borrowCompressor(encoding ContentEncoding, destination io.Writer) compressor {
	compressing := compressors[encoding].Get().(compressor)
	compressing.Reset(destination)
	return compressing
}

// returnCompressor gives back an encoder borrowCompressor lent.
func returnCompressor(encoding ContentEncoding, compressing compressor) {
	compressing.Reset(io.Discard)
	compressors[encoding].Put(compressing)
}

// negotiateEncoding is the first of preferred that acceptEncoding, the
// request's Accept-Encoding, takes with a weight above zero, or "" when
// it takes none. A weight of zero refuses an encoding, and * stands for
// every encoding not named.
func negotiateEncoding(acceptEncoding string, preferred []ContentEncoding) ContentEncoding {
	weights := map[string]float64{}
	for entry := range strings.SplitSeq(acceptEncoding, ",") {
		name, parameters, _ := strings.Cut(strings.TrimSpace(entry), ";")
		if name == "" {
			continue
		}
		weight := 1.0
		if _, value, found := strings.Cut(strings.TrimSpace(parameters), "q="); found {
			if parsed, err := strconv.ParseFloat(value, 64); err == nil {
				weight = parsed
			}
		}
		weights[strings.ToLower(name)] = weight
	}
	for _, encoding := range preferred {
		weight, named := weights[string(encoding)]
		if !named {
			weight, named = weights["*"]
		}
		if named && weight > 0 {
			return encoding
		}
	}
	return ""
}

// compressible is whether a body of mediaType gets smaller compressed:
// text, and the formats written as text, not pictures, video or archives,
// which are compressed already.
func compressible(contentType string) bool {
	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil {
		return false
	}
	if MediaType(mediaType) == MediaTypeEventStream {
		return false
	}
	if strings.HasPrefix(mediaType, "text/") {
		return true
	}
	switch MediaType(mediaType) {
	case MediaTypeJSON, MediaTypeProblemJSON, MediaTypeJavaScript, MediaTypeXML, MediaTypeSVG:
		return true
	}
	return strings.HasSuffix(mediaType, "+json") || strings.HasSuffix(mediaType, "+xml") ||
		mediaType == "application/wasm" || mediaType == "application/manifest+json"
}
