// Package download_trigger renders a button that downloads a file:
// Chakra UI's DownloadTrigger.
//
// It is a link with the download attribute, styled as a Button, so it
// needs no script: it points at a URL, or carries data generated in Go as
// a data URL.
//
//	DownloadTrigger("report.csv", Text("Download CSV")).Text(csv).MimeTypeCSV()
//	DownloadTrigger("manual.pdf", Text("Manual")).URL("/files/manual.pdf")
package download_trigger

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph,components/button -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
