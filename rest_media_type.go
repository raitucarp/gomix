package gomix

// MediaType is the kind of content a body holds, such as MediaTypeJSON.
type MediaType string

// The media types most APIs read and write.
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
	MediaTypeSVG           MediaType = "image/svg+xml"                     // a vector picture
)
