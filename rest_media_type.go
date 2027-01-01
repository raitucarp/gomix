package gomix

import "github.com/raitucarp/gomix/element"

// MediaType is the kind of content a body holds, such as MediaTypeJSON:
// the element package's, so a page and an API name kinds alike.
type MediaType = element.MediaType

// The media types most APIs read and write.
const (
	MediaTypeJSON          = element.MediaTypeJSON          // JSON, which APIs answer in by default
	MediaTypeProblemJSON   = element.MediaTypeProblemJSON   // a problem report in JSON, as RFC 9457 writes it
	MediaTypeForm          = element.MediaTypeForm          // the fields of an HTML form
	MediaTypeMultipartForm = element.MediaTypeMultipartForm // the fields and files of an HTML form
	MediaTypePlainText     = element.MediaTypePlainText     // plain text
	MediaTypeHTML          = element.MediaTypeHTML          // an HTML page
	MediaTypeCSS           = element.MediaTypeCSS           // a stylesheet
	MediaTypeJavaScript    = element.MediaTypeJavaScript    // a script
	MediaTypeEventStream   = element.MediaTypeEventStream   // events sent as they happen
	MediaTypeXML           = element.MediaTypeXML           // XML
	MediaTypePDF           = element.MediaTypePDF           // a PDF document
	MediaTypeOctetStream   = element.MediaTypeOctetStream   // bytes of no particular kind
	MediaTypePNG           = element.MediaTypePNG           // a PNG picture
	MediaTypeJPEG          = element.MediaTypeJPEG          // a JPEG picture
	MediaTypeWebP          = element.MediaTypeWebP          // a WebP picture
	MediaTypeSVG           = element.MediaTypeSVG           // a vector picture
)
