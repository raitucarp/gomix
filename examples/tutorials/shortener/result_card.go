package shortener

// resultCard shows a new short link, ready to share: in a field with a
// button that copies it, and as a QR code a phone can scan.
func resultCard(address string, link ShortLink) IsComponent {
	return Card(
		CardHeader(
			CardTitle(Text("Your short link")),
			CardDescription(Text(link.Target)),
		),
		CardBody(
			Stack(
				Clipboard(address,
					ClipboardLabel(Text("Short link")).For("short-link"),
					ClipboardControl(ClipboardInput().Id("short-link"), ClipboardTrigger()),
				),
				QRCode(address).Label("QR code of the short link"),
			).Gap(5),
		),
	)
}
