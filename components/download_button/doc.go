// Package download_button renders a button that downloads a file.
//
// It is a link with the download attribute, styled as a Button, so it
// needs no script: it points at a URL, or carries data generated in Go as
// a data URL.
//
//	DownloadButton("report.csv", Text("Download CSV")).Text(csv).MimeTypeCSV()
//	DownloadButton("manual.pdf", Text("Manual")).URL("/files/manual.pdf")
package download_button

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph,components/button -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
