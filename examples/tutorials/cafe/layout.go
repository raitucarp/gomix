package cafe

// layout is the frame of every page: each page writes its own header,
// since the language switcher needs the page's address.
func layout() IsComponent {
	return Container(Box(Slot()).AsMain()).SizeLg().Component().Py(12).FontSans()
}
