package element

// MediaType is the kind of content a file or body holds, such as
// MediaTypeJSON, written as its MIME type. A link, source, object or
// anchor says with one what it points at, so the browser can skip what it
// cannot read.
type MediaType string

// The media types pages and APIs use most.
const (
	MediaTypeJSON          MediaType = "application/json"                  // JSON, which APIs answer in by default
	MediaTypeProblemJSON   MediaType = "application/problem+json"          // a problem report in JSON, as RFC 9457 writes it
	MediaTypeForm          MediaType = "application/x-www-form-urlencoded" // the fields of an HTML form
	MediaTypeMultipartForm MediaType = "multipart/form-data"               // the fields and files of an HTML form
	MediaTypePlainText     MediaType = "text/plain"                        // plain text
	MediaTypeHTML          MediaType = "text/html"                         // an HTML page
	MediaTypeCSS           MediaType = "text/css"                          // a stylesheet
	MediaTypeJavaScript    MediaType = "text/javascript"                   // a script
	MediaTypeEventStream   MediaType = "text/event-stream"                 // events sent as they happen
	MediaTypeXML           MediaType = "application/xml"                   // XML
	MediaTypePDF           MediaType = "application/pdf"                   // a PDF document
	MediaTypeOctetStream   MediaType = "application/octet-stream"          // bytes of no particular kind
	MediaTypePNG           MediaType = "image/png"                         // a PNG picture
	MediaTypeJPEG          MediaType = "image/jpeg"                        // a JPEG picture
	MediaTypeWebP          MediaType = "image/webp"                        // a WebP picture
	MediaTypeAVIF          MediaType = "image/avif"                        // an AVIF picture
	MediaTypeGIF           MediaType = "image/gif"                         // a GIF picture, which may move
	MediaTypeSVG           MediaType = "image/svg+xml"                     // a vector picture
	MediaTypeIcon          MediaType = "image/x-icon"                      // an icon file, such as favicon.ico
	MediaTypeWOFF2         MediaType = "font/woff2"                        // a WOFF2 font
	MediaTypeWOFF          MediaType = "font/woff"                         // a WOFF font
	MediaTypeMP4           MediaType = "video/mp4"                         // an MP4 video
	MediaTypeWebM          MediaType = "video/webm"                        // a WebM video
	MediaTypeMP3           MediaType = "audio/mpeg"                        // an MP3 sound
	MediaTypeOgg           MediaType = "audio/ogg"                         // an Ogg sound
	MediaTypeRSS           MediaType = "application/rss+xml"               // an RSS feed
	MediaTypeAtom          MediaType = "application/atom+xml"              // an Atom feed
	MediaTypeManifest      MediaType = "application/manifest+json"         // a web app manifest
)
