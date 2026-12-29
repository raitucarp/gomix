package download_trigger

// MimeType is the media type of generated data (see Data and Text).
type MimeType string

const (
	MimeTypeText     MimeType = "text/plain;charset=utf-8"
	MimeTypeCSV      MimeType = "text/csv;charset=utf-8"
	MimeTypeJSON     MimeType = "application/json"
	MimeTypeHTML     MimeType = "text/html;charset=utf-8"
	MimeTypeSVG      MimeType = "image/svg+xml"
	MimeTypePNG      MimeType = "image/png"
	MimeTypePDF      MimeType = "application/pdf"
	MimeTypeBinary   MimeType = "application/octet-stream"
	MimeTypeCalendar MimeType = "text/calendar;charset=utf-8"
)
