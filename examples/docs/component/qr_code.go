package component

func init() {
	Register(ComponentPage{
		Name:        "QRCode",
		Summary:     "Text, such as a link, drawn as a QR code that phones can scan.",
		AlsoKnownAs: []string{"QR", "Barcode", "Matrix code"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicQRCode),
			Demonstrate("Sizes", qrCodeSizes),
			Demonstrate("Error correction", qrCodeErrorCorrection),
			Demonstrate("Palette", qrCodePalette),
			Demonstrate("Overlay", qrCodeWithOverlay),
			Demonstrate("Download", qrCodeDownload),
		},
		Parts: []AnatomyPart{
			Anatomy("QRCode", "div", "The light ground around the code."),
			Anatomy("frame", "svg", "The code, announced as an image named by Label."),
			Anatomy("pattern", "path", "The dark modules, drawn as one path."),
			Anatomy("overlay", "div", "A logo over the centre of the code."),
			Anatomy("QRCodeDownloadTrigger", "a", "Downloads the code as an SVG file."),
		},
		Accessibility: []string{
			"The code is an image named \"QR code\" by default; name it with what it holds, such as \"Link to the gomix site\".",
			"Put the text of the code on the page too, such as the link itself, for readers who cannot scan it.",
			"The overlay is decorative and hidden from assistive technology.",
		},
	})
}

func basicQRCode() IsComponent {
	return QRCode("https://gomix.raitucarp.name").Label("Link to the gomix site")
}

func qrCodeSizes() IsComponent {
	return Div(
		QRCode("https://gomix.raitucarp.name").SizeExtraSmall(),
		QRCode("https://gomix.raitucarp.name").SizeSmall(),
		QRCode("https://gomix.raitucarp.name").SizeMedium(),
		QRCode("https://gomix.raitucarp.name").SizeLarge(),
	).Element().Style(CssFlex(), ItemsEnd(), Gap(4))
}

func qrCodeErrorCorrection() IsComponent {
	return Div(
		QRCode("https://gomix.raitucarp.name").ErrorCorrectionLow(),
		QRCode("https://gomix.raitucarp.name").ErrorCorrectionMedium(),
		QRCode("https://gomix.raitucarp.name").ErrorCorrectionQuartile(),
		QRCode("https://gomix.raitucarp.name").ErrorCorrectionHigh(),
	).Element().Style(CssFlex(), ItemsEnd(), Gap(4))
}

func qrCodePalette() IsComponent {
	return Div(
		QRCode("https://gomix.raitucarp.name").PaletteBlue(),
		QRCode("https://gomix.raitucarp.name").PalettePurple(),
		QRCode("https://gomix.raitucarp.name").PaletteGreen(),
	).Element().Style(CssFlex(), Gap(4))
}

func qrCodeWithOverlay() IsComponent {
	return QRCode("https://gomix.raitucarp.name").ErrorCorrectionHigh().SizeLarge().
		Overlay(Icon(LuRocket()).SizeLarge().PaletteBlue())
}

func qrCodeDownload() IsComponent {
	code := QRCode("https://gomix.raitucarp.name").Label("Link to the gomix site")
	return Div(
		code,
		QRCodeDownloadTrigger(code, "gomix.svg", Icon(LuDownload()), Text("Download")),
	).Element().Style(CssFlex(), FlexCol(), ItemsStart(), Gap(3))
}
