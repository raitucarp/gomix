// Package qr_code renders text, such as a link, as a QR code: Chakra UI's
// QR Code.
//
// The code is encoded in Go when the page is built and drawn as one SVG
// path, so it needs no script and stays sharp at any size. Text is
// encoded as bytes (UTF-8) in the smallest code that holds it at the
// chosen error correction level. A DownloadTrigger links to the code as
// an SVG file.
//
//	QRCode("https://gomix.raitucarp.name").
//		SizeLarge().ErrorCorrectionHigh().Label("Link to the gomix site")
package qr_code

//gomix:alias QRCode

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
