package gomix

import (
	"encoding/json"
	"encoding/xml"
	"strings"
)

// BodyFormat is a format an API reads request bodies in and writes answers
// in: its media type, and how values are written in it and read from it.
// JSONFormat and XMLFormat come with gomix; any other, such as CBOR or
// MessagePack, is a BodyFormat of your own.
type BodyFormat struct {
	MediaType MediaType
	Encode    func(value any) ([]byte, error)
	Decode    func(body []byte, value any) error
	// Reads tells whether the format reads a body sent as mediaType; left
	// nil, it reads its own MediaType only.
	Reads func(mediaType MediaType) bool
}

// JSONFormat writes and reads JSON. It reads any media type in JSON, such
// as application/merge-patch+json, too.
func JSONFormat() BodyFormat {
	return BodyFormat{
		MediaType: MediaTypeJSON,
		Encode:    json.Marshal,
		Decode:    json.Unmarshal,
		Reads: func(mediaType MediaType) bool {
			return mediaType == MediaTypeJSON || strings.HasSuffix(string(mediaType), "+json")
		},
	}
}

// XMLFormat writes and reads XML, with encoding/xml: a struct's fields say
// their names with xml tags.
func XMLFormat() BodyFormat {
	return BodyFormat{
		MediaType: MediaTypeXML,
		Encode:    xml.Marshal,
		Decode:    xml.Unmarshal,
		Reads: func(mediaType MediaType) bool {
			return mediaType == MediaTypeXML || mediaType == "text/xml" || strings.HasSuffix(string(mediaType), "+xml")
		},
	}
}

// BodyFormats are the formats the API reads and writes bodies in, the one
// it prefers first. Left out, the API speaks JSON alone. Each answer is
// written in the format the request's Accept header prefers; a request
// that accepts none of them is answered with StatusNotAcceptable.
//
//	RestAPI(BodyFormats(JSONFormat(), XMLFormat()), ...)
func BodyFormats(formats ...BodyFormat) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return RestScope, func(...any) {
			app.rest.formats = formats
		}
	}
}

// bodyFormats are the formats the API speaks: those BodyFormats names, or
// JSON.
func (api *restAPI) bodyFormats() []BodyFormat {
	if len(api.formats) == 0 {
		return []BodyFormat{JSONFormat()}
	}
	return api.formats
}

// reads tells whether the format reads a body sent as mediaType.
func (format BodyFormat) reads(mediaType MediaType) bool {
	if format.Reads != nil {
		return format.Reads(mediaType)
	}
	return mediaType == format.MediaType
}

// mediaTypes are the media types of formats, for a problem that lists
// them.
func mediaTypes(formats []BodyFormat) string {
	names := make([]string, 0, len(formats))
	for _, format := range formats {
		names = append(names, string(format.MediaType))
	}
	return strings.Join(names, ", ")
}
