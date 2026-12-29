package download_trigger

import "encoding/base64"

// URL downloads the file at url. Browsers honour the file name only for
// files on the page's own origin.
func (download *RootComponent) URL(url string) *RootComponent {
	download.url, download.data = url, nil
	download.render()
	return download
}

// Data downloads content, generated in Go when the page renders. It is
// embedded in the page, so keep it small.
func (download *RootComponent) Data(content []byte) *RootComponent {
	download.url, download.data = "", content
	download.render()
	return download
}

// Text downloads text, as plain text unless MimeType says otherwise.
func (download *RootComponent) Text(content string) *RootComponent {
	if download.mimeType == MimeTypeBinary {
		download.mimeType = MimeTypeText
	}
	return download.Data([]byte(content))
}

// MimeType sets the media type of the data.
func (download *RootComponent) MimeType(mimeType MimeType) *RootComponent {
	download.mimeType = mimeType
	download.render()
	return download
}

// render points the link at the file and names it.
func (download *RootComponent) render() {
	address := download.url
	if download.data != nil {
		address = "data:" + string(download.mimeType) + ";base64," + base64.StdEncoding.EncodeToString(download.data)
	}
	download.button.AsLink(address)
	download.button.Element().AddAttribute("download", download.fileName)
}
